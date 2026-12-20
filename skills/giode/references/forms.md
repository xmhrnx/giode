# Forms

Build the form once, outside the per-frame view. Return the same `profile` element each
frame so the editors keep their text, selection and focus. The labels, required markers
and validation messages update as the user edits.

```gox tab="GOX"
profile := <form gap="12" onSubmit={save}>
	<errorSummary />
	<input name="name" label="Name" required="Enter your name" maxLength={80}>Your name</input>
	<input name="email" label="Email" placeholder="you@example.com" required email />
	<select name="plan" label="Plan" required>
		<option>Free</option>
		<option>Pro</option>
	</select>
	<button submit>Save</button>
</form>
```
```go tab="Go"
import "github.com/xmhrnx/giode/v2/ui/form"

f := form.New().OnSubmit(save)
profile := giode.Stack(giode.Styles{Gap: 12},
	f.ErrorSummary(),
	f.InputRow("name", "Name", giode.Input.Text("Your name"),
		form.Required("Enter your name"), form.MaxLength(80)),
	f.InputRow("email", "Email", giode.Input.Text("you@example.com"),
		form.Required(), form.Email()),
	f.ChoiceRow("plan", "Plan", giode.Input.Select(giode.Styles{}, "Free", "Pro"), form.Required()),
	giode.Button("Save").OnClick(f.Submit),
)
```

The form stacks its children vertically. Pressing Save validates the fields, then calls
`save(values map[string]string)` with the keys `name`, `email` and `plan`. GOX creates
the form and registers its fields for you.

- Give each registered `<input>` a unique `name` for the submitted map and a `label` for
  its row and screen readers. Use child text or `placeholder` for the hint.
- Use `required` for the default message or `required="Enter your name"` for your own.
  On named fields, `minLength` and `maxLength` validate character counts. An ordinary
  unnamed input keeps its usual editing limit and stays out of the submitted map.
- Use `email` to check an address. Pass additional rules in order with
  `rules={form.Pattern(re, "Use five digits"), form.Check(checkCode)}`.
- Place fields directly in the form or inside layouts such as `<row>`. Put
  `<errorSummary />` where the list of problems should appear.

## Reset and track changes

Use `bind` to keep a handle to the form. In this example `save` returns an error.
Calling `MarkClean` after a successful save makes Reset restore the saved value.

```gox tab="GOX"
import "github.com/xmhrnx/giode/v2/ui/form"

f := form.New()
contact := <form bind={f} gap="12" onSubmit={func(values map[string]string) {
	if err := save(values); err == nil {
		f.MarkClean()
	}
}}>
	<input name="email" label="Email" required email />
	<row gap="8">
		<button onClick={f.Reset}>Reset</button>
		<button submit>Save</button>
	</row>
</form>
```
```go tab="Go"
import "github.com/xmhrnx/giode/v2/ui/form"

f := form.New()
f.OnSubmit(func(values map[string]string) {
	if err := save(values); err == nil {
		f.MarkClean()
	}
})
contact := giode.Stack(giode.Styles{Gap: 12},
	f.InputRow("email", "Email", giode.Input.Text(""), form.Required(), form.Email()),
	giode.Row(giode.Styles{Gap: 8},
		giode.Button("Reset").OnClick(f.Reset),
		giode.Button("Save").OnClick(f.Submit),
	),
)
```

## Other controls

The same `name`, `label` and validation props work on these controls.

| GOX tags | Submitted value |
| --- | --- |
| `input`, `textInput`, `passwordInput`, `textarea` | Text, with validation on blur |
| `autocomplete`, `pinInput`, `maskInput`, `phoneInput`, `jsonInput`, `maskedDateInput` | Editor text |
| `select`, `nativeSelect`, `segmented`, `segmentedControl` | Selected option text |
| `checkbox`, `switch`, `radio`, `toggle`, `burger` | `"true"` when checked and `""` otherwise, so `required` enforces acceptance |
| `number`, `numberInput` | Decimal string |

Wrap a custom control in `<field>`. Its `get` reads the current string value and its
optional `set` restores it on reset. Here an existing control owns the selection.

```gox tab="GOX"
plan := <select>
	<option>Free</option>
	<option>Pro</option>
</select>
billing := <form onSubmit={save}>
	<field name="plan" label="Plan" get={plan.Value} required>
		{plan}
	</field>
	<button submit>Save</button>
</form>
```
```go tab="Go"
plan := giode.Input.Select(giode.Styles{}, "Free", "Pro")
f := form.New().OnSubmit(save)
billing := giode.Stack(giode.Styles{},
	f.Value("plan", "Plan", plan.Value, nil, form.Required()).Row(plan),
	giode.Button("Save").OnClick(f.Submit),
)
```

In Go, `InputRow` registers and renders an editor. Use `Input` or `Value` to register
separately, then `Row` to show the label, control and error. Use `form.Label` for the
label alone.

## Validation and changes

Errors show once the user has left a field or tried to submit, and then follow every edit, so
an error goes as soon as it's fixed. `Submit` validates everything, focuses the first wrong
field and calls the `OnSubmit` handler only when all are valid. After a failed attempt, `ErrorSummary` announces the problem
count. Each focusable field has a keyboard-accessible link named with its label and error.
For a custom control, use `<field focus={control.Focus} ...>` or `Field.Focus` in Go
to enable its link.

| Rule | |
|---|---|
| `Required(msg...)` | not empty or spaces |
| `MinLength(n)`, `MaxLength(n)` | characters |
| `Email()` | an email address |
| `Pattern(re, msg)` | matches a regular expression |
| `Number(lo, hi)` | a number in range |
| `Matches(get, msg)` | equals another value, as a password confirmation |
| `Check(fn)` | any check returning an error |

Rules other than `Required` let an empty value pass. `Dirty`, `DirtyFields`, `MarkClean` and
`Reset` track and undo changes: ask before leaving with unsaved changes, or enable Save only
when something changed. `Values` and `Errors` read the form.
