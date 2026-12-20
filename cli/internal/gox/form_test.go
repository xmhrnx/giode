package gox

import (
	"strings"
	"testing"
)

func TestFormControls(t *testing.T) {
	got := compactChildCalls(t, `import forms "github.com/xmhrnx/giode/v2/ui/form"
var profile = <FoRm bind={makeForm()} onSubmit={save} gap="12">
    <errorSummary />
    <row>
        <input label="Email" name="email" required="Missing" email onBlur={logBlur}>you@example.com</input>
        <PasswordInput name="pass" label="Password" minLength={8} rules={check} />
    </row>
    <select name="plan" label="Plan"><option>Pro</option></select>
    <checkbox name="accept" label="Terms" required />
    <number name="count" label="Quantity" value={1} />
    <pinInput name="pin" label="Code" />
    <field name="x" label="X" get={read} set={write} focus={focus} required>{widget}</field>
    <button submit>Save</button>
</form>
var plain = <input required maxLength={8}>Outside</input>
`)
	for _, want := range []string{
		"gox_fields.OnSubmit(save)", "gox_fields.ErrorSummary()",
		`InputRow("email", "Email", gox_giode.Input.Text("you@example.com").OnBlur(logBlur), forms.Required("Missing"), forms.Email())`,
		`forms.MinLength(8), check`,
		`ChoiceRow("plan", "Plan", gox_giode.Input.Select(gox_giode.Styles{}, "Pro"))`,
		`CheckRow("accept", "Terms"`, `NumberRow("count", "Quantity"`, `TextRow("pin", "Code"`,
		`Value("x", "X", read, write, forms.Required()).Focus(focus).Row(widget)`,
		`Button("Save").OnClick(gox_fields.Submit)`,
		`Input.Text("Outside").Required(true).MaxLength(8)`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
	if strings.Count(got, "makeForm()") != 1 || strings.Count(got, formPath) != 1 {
		t.Fatal(got)
	}
}

func TestImplicitFormAndCustomTags(t *testing.T) {
	got := compactChildCalls(t, `
func Input(name string) any { return name }
var panel = <form><input name="mine" /><button submit>OK</button></form>
`)
	if !strings.Contains(got, "gox_form.New()") || !strings.Contains(got, `Input("mine")`) {
		t.Fatal(got)
	}
}

func TestInvalidFormProps(t *testing.T) {
	for _, tc := range []struct{ src, want string }{
		{`<input name="x" />`, "label"},
		{`<field label="X">{x}</field>`, "name"},
		{`<field name="x" label="X">{x}</field>`, "get"},
		{`<field name="x" label="X" get={read} />`, "one control"},
		{`<button submit onClick={save} />`, "submit or onClick"},
		{`<errorSummary>Hi</errorSummary>`, "no attributes or children"},
	} {
		src := []byte("package demo\nvar x = <form>" + tc.src + "</form>\n")
		if _, err := Generate("form.gox", src, nil); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: want %q, got %v", tc.src, tc.want, err)
		}
	}
}

func TestExtendMenu(t *testing.T) {
	got := compactChildCalls(t, `func add(m *giode.MenuElement) {
		<menu bind={m}><separator/><item label="Copy" onClick={copyPath}/></menu>
	}`)
	if !strings.Contains(got, `(m).Separator().Item("Copy", copyPath)`) {
		t.Fatal(got)
	}
}
