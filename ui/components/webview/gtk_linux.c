//go:build linux && !android && !nox11 && cgo

#include <X11/Xlib.h>
#include <dlfcn.h>
#include <stdint.h>
#include <stdlib.h>

extern void giodeGTKJob(uintptr_t);
extern void giodeGTKEvent(uint64_t, int, const char *);
extern void giodeGTKScriptResult(uintptr_t, const char *, const char *);

typedef struct { unsigned domain; int code; char *message; } GError;
typedef void (*AsyncReady)(void *, void *, void *);

// WebKitGTK 4.1 and its GTK 3 dependencies share the same loader handle.
#define SYMBOLS(X) \
 X(void, gdk_set_allowed_backends, const char *) \
 X(int, gtk_init_check, int *, char ***) \
 X(void, gtk_main, void) \
 X(unsigned, g_idle_add, int (*)(void *), void *) \
 X(void *, gdk_display_get_default, void) \
 X(Display *, gdk_x11_display_get_xdisplay, void *) \
 X(Window, gdk_x11_window_get_xid, void *) \
 X(void *, gtk_window_new, int) \
 X(void, gtk_window_resize, void *, int, int) \
 X(void, gtk_container_add, void *, void *) \
 X(void, gtk_widget_realize, void *) \
 X(void *, gtk_widget_get_window, void *) \
 X(void, gtk_widget_show_all, void *) \
 X(void, gtk_widget_hide, void *) \
 X(void, gtk_widget_destroy, void *) \
 X(int, gtk_widget_get_scale_factor, void *) \
 X(unsigned long, g_signal_connect_data, void *, const char *, void (*)(void), void *, void *, int) \
 X(unsigned, g_signal_handlers_disconnect_matched, void *, unsigned, unsigned, unsigned, void *, void *, void *) \
 X(void *, webkit_web_view_new, void) \
 X(const char *, webkit_web_view_get_uri, void *) \
 X(void, webkit_web_view_load_uri, void *, const char *) \
 X(void, webkit_web_view_load_html, void *, const char *, const char *) \
 X(void, webkit_web_view_go_back, void *) \
 X(void, webkit_web_view_go_forward, void *) \
 X(void, webkit_web_view_reload, void *) \
 X(void, webkit_web_view_stop_loading, void *) \
 X(void, webkit_web_view_evaluate_javascript, void *, const char *, long, const char *, const char *, void *, AsyncReady, void *) \
 X(void *, webkit_web_view_evaluate_javascript_finish, void *, void *, GError **) \
 X(int, jsc_value_is_string, void *) \
 X(char *, jsc_value_to_string, void *) \
 X(void, g_object_unref, void *) \
 X(void, g_error_free, GError *) \
 X(void, g_free, void *)

#define DECLARE(ret,name,...) static ret (*name)(__VA_ARGS__);
SYMBOLS(DECLARE)

const char *giode_gtk_init(void) {
	void *lib = dlopen("libwebkit2gtk-4.1.so.0", RTLD_NOW | RTLD_LOCAL);
	if (!lib) return dlerror();
#define LOAD(ret,name,...) if (!(name = dlsym(lib, #name))) return dlerror();
	SYMBOLS(LOAD)
	gdk_set_allowed_backends("x11");
	if (!gtk_init_check(NULL, NULL)) return "GTK cannot open the X11 display";
	return NULL;
}

void giode_gtk_run(void) { gtk_main(); }
static int run_job(void *job) { giodeGTKJob((uintptr_t)job); return 0; }
void giode_gtk_post(uintptr_t job) { g_idle_add(run_job, (void *)job); }

typedef struct {
	void *window, *web;
	Display *display;
	Window xid;
	uint64_t token;
	int failed;
} Browser;

static void changed(void *web, int state, Browser *v) {
	if (state == 0) v->failed = 0;
	if (state == 0 || (state == 3 && !v->failed))
		giodeGTKEvent(v->token, state == 3, webkit_web_view_get_uri(web));
}

static int failed(void *web, int state, const char *uri, GError *err, Browser *v) {
	v->failed = 1;
	giodeGTKEvent(v->token, 2, err->message);
	return 0;
}

static int focus(void *web, void *event, Browser *v) {
	XSetInputFocus(v->display, v->xid, RevertToParent, CurrentTime);
	return 0;
}

void *giode_web_create(Window parent, uint64_t token) {
	Browser *v = calloc(1, sizeof(*v));
	if (!v) return NULL;
	v->token = token;
	v->display = gdk_x11_display_get_xdisplay(gdk_display_get_default());
	// Realize while hidden. Reparent before mapping so no top-level
	// window appears, even for a single frame.
	v->window = gtk_window_new(1); // GTK_WINDOW_POPUP
	v->web = webkit_web_view_new();
	gtk_container_add(v->window, v->web);
	gtk_widget_realize(v->window);
	v->xid = gdk_x11_window_get_xid(gtk_widget_get_window(v->window));
	XReparentWindow(v->display, v->xid, parent, 0, 0);
	g_signal_connect_data(v->web, "load-changed", (void (*)(void))changed, v, NULL, 0);
	g_signal_connect_data(v->web, "load-failed", (void (*)(void))failed, v, NULL, 0);
	g_signal_connect_data(v->web, "button-press-event", (void (*)(void))focus, v, NULL, 0);
	return v;
}

void giode_web_place(Browser *v, int x, int y, int width, int height) {
	if (!width || !height) {
		gtk_widget_hide(v->window);
		return;
	}
	int scale = gtk_widget_get_scale_factor(v->window);
	gtk_window_resize(v->window, (width + scale - 1) / scale, (height + scale - 1) / scale);
	gtk_widget_show_all(v->window);
	XMoveResizeWindow(v->display, v->xid, x, y, width, height);
	XFlush(v->display);
}

void giode_web_command(Browser *v, int op, const char *value) {
	switch (op) {
	case 0: webkit_web_view_load_uri(v->web, value); break;
	case 1: webkit_web_view_load_html(v->web, value, NULL); break;
	case 2: webkit_web_view_go_back(v->web); break;
	case 3: webkit_web_view_go_forward(v->web); break;
	case 4: webkit_web_view_reload(v->web); break;
	case 5: webkit_web_view_stop_loading(v->web); break;
	}
}

void giode_web_close(Browser *v) {
	// G_SIGNAL_MATCH_DATA removes our callbacks even if WebKit retains the view.
	g_signal_handlers_disconnect_matched(v->web, 1u << 4, 0, 0, NULL, NULL, v);
	gtk_widget_destroy(v->window);
	free(v);
}

static void script_result(void *web, void *result, void *token) {
	GError *err = NULL;
	void *value = webkit_web_view_evaluate_javascript_finish(web, result, &err);
	char *text = value && jsc_value_is_string(value) ? jsc_value_to_string(value) : NULL;
	const char *failure = err ? err->message : (text ? NULL : "JavaScript must return a string");
	giodeGTKScriptResult((uintptr_t)token, text, failure);
	if (text) g_free(text);
	if (value) g_object_unref(value);
	if (err) g_error_free(err);
}

void giode_web_eval(Browser *v, const char *script, uintptr_t reply) {
	webkit_web_view_evaluate_javascript(v->web, script, -1, NULL, NULL, NULL, script_result, (void *)reply);
}
