# Routing

`giode/ui/router` is a simple navigation layer. Views are functions that build elements; the
router renders the active one.

```gox tab="GOX"
router := <newRouter>
	<route path="/" view={home} />
	<route path="/settings"><settings /></route>
</newRouter>

<box>{router}</box>
```
```go tab="Go"
router := giode.NewRouter(
	giode.Route{Path: "/", View: func() giode.Element { return home() }},
	giode.Route{Path: "/settings", View: func() giode.Element { return settings() }},
)

// in the view (the router is an element):
giode.Box(giode.Styles{}, router)
```

## API

| Member | Description |
| --- | --- |
| `NewRouter(routes ...Route) *Router` | Creates the router; the first route is shown initially. |
| `Navigate(path string)` | Switches to a path, replacing the current history entry. |
| `Push(path string)` | Navigates, keeping the current path on the history stack. |
| `Back() bool` | Returns to the previous path. While there is history, the system Back button (Android) does the same. |
| `Current() string` | Active path. |
| `NotFound(v View) *Router` | View for unknown paths. |
| `Link(path, text string, st ...Styles) *Router` | Element that navigates when clicked. |

```gox tab="GOX"
// Navigate from any callback.
router.Push("/settings")

// Render a link in the view.
<box><router.Link props={"/settings", "Settings"} /></box>
```
```go tab="Go"
// navigate from any callback
router.Push("/settings")

// or render a link
giode.Box(giode.Styles{}, router.Link("/settings", "Settings"))
```

Views are built only when their route is active. Stateful components used by a view must
live outside the view closure.

## Nested routes and browser history

Keep the router across frames. Child paths are relative to their parent. A guard
receives the old and requested paths. Returning false keeps the current view.
Exact paths win, then dynamic patterns in declaration order. A final
`*rest` captures the remaining path. Both `:id` and `{id}` match one segment.

```gox
var r *giode.Router
r = <newRouter guard={func(from, to string) bool { return canLeave(from) }}>
    <route path="/" view={home} />
    <route path="/teams/:team">
        <route path="messages/:id" view={func() giode.Element {
            return <text>{r.Param("team") + " / " + r.Param("id")}</text>
        }} />
    </route>
</newRouter>
```

A link to `#/teams/go/messages/42?tab=files` opens that view on the web.
Read the query with `r.Query().Get("tab")`. Link and Push add history entries.
Navigate replaces only the active entry. Browser back and forward follow the
URL. Set `local={true}` on additional embedded routers to keep their navigation
independent. Pass a path from a native deep-link callback to Push or Navigate.
