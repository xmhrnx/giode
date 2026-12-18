//go:build linux && !android && !nox11 && cgo

#include <X11/Xlib.h>
#include <dlfcn.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
extern void giodeControlEvent(uint64_t, const char *);

// Keep GTK a runtime dependency. No GTK headers or link flags are needed.
typedef void *Obj;
#define GTK_API(X)                                                                                         \
    X(Obj, gdk_display_get_default, void)                                                                  \
    X(Display *, gdk_x11_display_get_xdisplay, Obj)                                                        \
    X(Window, gdk_x11_window_get_xid, Obj)                                                                 \
    X(Obj, gtk_window_new, int)                                                                            \
    X(void, gtk_window_resize, Obj, int, int)                                                              \
    X(void, gtk_container_add, Obj, Obj)                                                                   \
    X(void, gtk_widget_realize, Obj)                                                                       \
    X(Obj, gtk_widget_get_window, Obj)                                                                     \
    X(void, gtk_widget_show_all, Obj)                                                                      \
    X(void, gtk_widget_hide, Obj)                                                                          \
    X(void, gtk_widget_destroy, Obj)                                                                       \
    X(void, gtk_widget_grab_focus, Obj)                                                                    \
    X(void, gtk_widget_set_sensitive, Obj, int)                                                            \
    X(int, gtk_widget_get_scale_factor, Obj)                                                               \
    X(Obj, gtk_widget_get_accessible, Obj)                                                                 \
    X(void, atk_object_set_name, Obj, const char *)                                                        \
    X(Obj, gtk_widget_get_style_context, Obj)                                                              \
    X(Obj, gtk_css_provider_new, void)                                                                     \
    X(int, gtk_css_provider_load_from_data, Obj, const char *, long, Obj)                                  \
    X(void, gtk_style_context_add_provider, Obj, Obj, unsigned)                                            \
    X(Obj, gtk_button_new, void)                                                                           \
    X(void, gtk_button_set_label, Obj, const char *)                                                       \
    X(Obj, gtk_check_button_new, void)                                                                     \
    X(void, gtk_toggle_button_set_active, Obj, int)                                                        \
    X(int, gtk_toggle_button_get_active, Obj)                                                              \
    X(Obj, gtk_switch_new, void)                                                                           \
    X(int, gtk_switch_get_active, Obj)                                                                     \
    X(void, gtk_switch_set_active, Obj, int)                                                               \
    X(Obj, gtk_entry_new, void)                                                                            \
    X(Obj, gtk_search_entry_new, void)                                                                     \
    X(void, gtk_entry_set_visibility, Obj, int)                                                            \
    X(void, gtk_entry_set_placeholder_text, Obj, const char *)                                             \
    X(void, gtk_entry_set_text, Obj, const char *)                                                         \
    X(const char *, gtk_entry_get_text, Obj)                                                               \
    X(Obj, gtk_text_view_new, void)                                                                        \
    X(void, gtk_text_view_set_wrap_mode, Obj, int)                                                         \
    X(Obj, gtk_text_view_get_buffer, Obj)                                                                  \
    X(void, gtk_text_buffer_set_text, Obj, const char *, int)                                              \
    X(void, gtk_text_buffer_get_bounds, Obj, Obj, Obj)                                                     \
    X(char *, gtk_text_buffer_get_text, Obj, Obj, Obj, int)                                                \
    X(Obj, gtk_scale_new_with_range, int, double, double, double)                                          \
    X(void, gtk_scale_set_draw_value, Obj, int)                                                            \
    X(void, gtk_range_set_value, Obj, double)                                                              \
    X(double, gtk_range_get_value, Obj)                                                                    \
    X(Obj, gtk_progress_bar_new, void)                                                                     \
    X(void, gtk_progress_bar_set_fraction, Obj, double)                                                    \
    X(Obj, gtk_dialog_new_with_buttons, const char *, Obj, int, const char *, ...)                         \
    X(Obj, gtk_dialog_get_content_area, Obj)                                                               \
    X(void, gtk_window_present, Obj)                                                                       \
    X(Obj, gtk_box_new, int, int)                                                                          \
    X(Obj, gtk_label_new, const char *)                                                                    \
    X(Obj, gtk_spin_button_new_with_range, double, double, double)                                         \
    X(int, gtk_spin_button_get_value_as_int, Obj)                                                          \
    X(void, gtk_spin_button_set_value, Obj, double)                                                        \
    X(void, gtk_spin_button_set_wrap, Obj, int)                                                            \
    X(void, gtk_entry_set_width_chars, Obj, int)                                                           \
    X(Obj, gtk_calendar_new, void)                                                                         \
    X(void, gtk_calendar_get_date, Obj, unsigned *, unsigned *, unsigned *)                                \
    X(int, gtk_calendar_select_month, Obj, unsigned, unsigned)                                             \
    X(void, gtk_calendar_select_day, Obj, unsigned)                                                        \
    X(Obj, gtk_combo_box_text_new, void)                                                                   \
    X(void, gtk_combo_box_text_append_text, Obj, const char *)                                             \
    X(void, gtk_combo_box_text_remove_all, Obj)                                                            \
    X(void, gtk_combo_box_set_active, Obj, int)                                                            \
    X(int, gtk_combo_box_get_active, Obj)                                                                  \
    X(unsigned long, g_signal_connect_data, Obj, const char *, void (*)(void), Obj, Obj, int)              \
    X(void, g_object_unref, Obj)                                                                           \
    X(void, g_free, Obj)                                                                                   \
    X(double, g_ascii_strtod, const char *, char **)                                                       \
    X(char *, g_ascii_dtostr, char *, int, double)

#define DECL(ret, name, ...) static ret (*name)(__VA_ARGS__);
GTK_API(DECL)

static int load_symbols(void) {
    static int ready;
    if (ready)
        return 1;
    Obj lib = dlopen("libgtk-3.so.0", RTLD_NOW | RTLD_LOCAL);
    if (!lib)
        return 0;
#define LOAD(ret, name, ...)                                                                               \
    if (!(name = dlsym(lib, #name)))                                                                       \
        return 0;
    GTK_API(LOAD)
    ready = 1;
    return 1;
}

enum Kind { BUTTON, CHECK, SWITCH, ENTRY, TEXT, SLIDER, PROGRESS, COMBO, CALENDAR, DATE, CLOCK };
typedef struct {
    Display *display;
    Window clip, xid;
    Obj window, widget, css, dialog, calendar, hour, minute;
    enum Kind kind;
    uint64_t token;
    int updating;
} Control;

static void changed(Obj obj, Control *c) {
    if (c->updating)
        return;
    char buf[64] = "";
    const char *s = buf;
    switch (c->kind) {
    case ENTRY:
        s = gtk_entry_get_text(obj);
        break;
    case CLOCK:
        snprintf(buf, sizeof buf, "%02d:%02d", gtk_spin_button_get_value_as_int(c->hour),
                 gtk_spin_button_get_value_as_int(c->minute));
        break;
    case CHECK:
        s = gtk_toggle_button_get_active(obj) ? "true" : "false";
        break;
    case COMBO:
        snprintf(buf, sizeof buf, "%d", gtk_combo_box_get_active(obj));
        break;
    case SLIDER:
        g_ascii_dtostr(buf, sizeof buf, gtk_range_get_value(obj));
        break;
    case CALENDAR: {
        unsigned y, m, d;
        gtk_calendar_get_date(obj, &y, &m, &d);
        snprintf(buf, sizeof buf, "%04u-%02u-%02u", y, m + 1, d);
        break;
    }
    case TEXT: {
        // GtkTextIter is opaque and fits in 80 bytes on GTK 3.
        uintptr_t first[32], last[32];
        gtk_text_buffer_get_bounds(obj, first, last);
        char *text = gtk_text_buffer_get_text(obj, first, last, 1);
        giodeControlEvent(c->token, text);
        g_free(text);
        return;
    }
    default:
        break;
    }
    giodeControlEvent(c->token, s);
}
static void switched(Obj obj, Obj spec, Control *c) {
    if (!c->updating)
        giodeControlEvent(c->token, gtk_switch_get_active(obj) ? "true" : "false");
}
void gn_focus(Control *c) {
    if (c->updating)
        return;
    XWindowAttributes attr;
    if (XGetWindowAttributes(c->display, c->xid, &attr) && attr.map_state == IsViewable)
        XSetInputFocus(c->display, c->xid, RevertToParent, CurrentTime);
    gtk_widget_grab_focus(c->hour ? c->hour : c->widget);
}
static int focus_press(Obj obj, Obj ev, Control *c) {
    gn_focus(c);
    return 0;
}
#define CONNECT(obj, signal, fn) g_signal_connect_data(obj, signal, (void (*)(void))fn, c, NULL, 0)

// Keep the dialog nonblocking. A frame can hide or remove the picker
// while the user is choosing a day.
static void pick_day(Obj dialog, int response, Control *c) {
    if (response == -5) { // GTK_RESPONSE_OK
        unsigned y, m, d;
        char date[40];
        gtk_calendar_get_date(c->calendar, &y, &m, &d);
        snprintf(date, sizeof date, "%04u-%02u-%02u", y, m + 1, d);
        gtk_button_set_label(c->widget, date);
        giodeControlEvent(c->token, date);
    }
    gtk_widget_hide(dialog);
}
static int dismiss_day(Obj dialog, Obj event, Control *c) {
    gtk_widget_hide(dialog);
    return 1;
}
static void open_day(Obj button, Control *c) {
    gtk_widget_show_all(c->dialog);
    gtk_window_present(c->dialog);
}
static Obj spinner(Control *c, int limit) {
    Obj spin = gtk_spin_button_new_with_range(0, limit, 1);
    gtk_spin_button_set_wrap(spin, 1);
    gtk_entry_set_width_chars(spin, 2);
    CONNECT(spin, "value-changed", changed);
    gtk_container_add(c->widget, spin);
    return spin;
}

Control *gn_create(Window parent, const char *kind, uint64_t token) {
    if (!load_symbols())
        return NULL;
    Control *c = calloc(1, sizeof(*c));
    if (!c)
        return NULL;
    c->token = token;
    const char *signal = NULL;
#define IS(name) (!strcmp(kind, name))
    if (IS("button") || IS("floating")) {
        c->kind = BUTTON;
        c->widget = gtk_button_new();
        signal = "clicked";
    } else if (IS("checkbox")) {
        c->kind = CHECK;
        c->widget = gtk_check_button_new();
        signal = "toggled";
    } else if (IS("switch")) {
        c->kind = SWITCH;
        c->widget = gtk_switch_new();
        CONNECT(c->widget, "notify::active", switched);
    } else if (IS("text") || IS("password") || IS("search")) {
        c->kind = ENTRY;
        c->widget = IS("search") ? gtk_search_entry_new() : gtk_entry_new();
        if (IS("password"))
            gtk_entry_set_visibility(c->widget, 0);
        signal = "changed";
    } else if (IS("date")) {
        c->kind = DATE;
        c->widget = gtk_button_new();
        gtk_button_set_label(c->widget, "Choose date");
        c->dialog = gtk_dialog_new_with_buttons("Choose date", NULL, 0, "Cancel", -6, "OK", -5, NULL);
        c->calendar = gtk_calendar_new();
        gtk_container_add(gtk_dialog_get_content_area(c->dialog), c->calendar);
        CONNECT(c->dialog, "response", pick_day);
        CONNECT(c->dialog, "delete-event", dismiss_day);
        CONNECT(c->widget, "clicked", open_day);
    } else if (IS("time")) {
        c->kind = CLOCK;
        c->widget = gtk_box_new(0, 2);
        c->hour = spinner(c, 23);
        gtk_container_add(c->widget, gtk_label_new(":"));
        c->minute = spinner(c, 59);
    } else if (IS("textarea")) {
        c->kind = TEXT;
        c->widget = gtk_text_view_new();
        gtk_text_view_set_wrap_mode(c->widget, 3);
        CONNECT(gtk_text_view_get_buffer(c->widget), "changed", changed);
    } else if (IS("slider")) {
        c->kind = SLIDER;
        c->widget = gtk_scale_new_with_range(0, 0, 1, .001);
        gtk_scale_set_draw_value(c->widget, 0);
        signal = "value-changed";
    } else if (IS("progress")) {
        c->kind = PROGRESS;
        c->widget = gtk_progress_bar_new();
    } else if (IS("select")) {
        c->kind = COMBO;
        c->widget = gtk_combo_box_text_new();
        signal = "changed";
    } else if (IS("calendar")) {
        c->kind = CALENDAR;
        c->widget = gtk_calendar_new();
        signal = "day-selected";
    } else {
        free(c);
        return NULL;
    }
    if (signal)
        CONNECT(c->widget, signal, changed);
    CONNECT(c->widget, "button-press-event", focus_press);
    c->css = gtk_css_provider_new();
    gtk_style_context_add_provider(gtk_widget_get_style_context(c->widget), c->css, 600);
    c->display = gdk_x11_display_get_xdisplay(gdk_display_get_default());
    c->window = gtk_window_new(1);
    gtk_container_add(c->window, c->widget);
    gtk_widget_realize(c->window);
    c->xid = gdk_x11_window_get_xid(gtk_widget_get_window(c->window));
    c->clip = XCreateSimpleWindow(c->display, parent, 0, 0, 1, 1, 0, 0, 0);
    XReparentWindow(c->display, c->xid, c->clip, 0, 0);
    return c;
}

void gn_option(Control *c, const char *option) {
    c->updating = 1;
    if (option)
        gtk_combo_box_text_append_text(c->widget, option);
    else
        gtk_combo_box_text_remove_all(c->widget);
    c->updating = 0;
}
void gn_apply(Control *c, const char *label, const char *hint, const char *value, const char *name,
              int disabled, const char *accent, double font, int dark) {
    c->updating = 1;
    Obj w = c->widget;
    gtk_widget_set_sensitive(w, !disabled);
    atk_object_set_name(gtk_widget_get_accessible(w), *name ? name : (*label ? label : hint));
    char size[48] = "", css[256];
    if (font > 0)
        snprintf(size, sizeof size, "font-size:%dpx;", (int)font);
    const char *color = dark ? "#eeeeee" : "#212121";
    char rgb[8];
    if (*accent) {
        snprintf(rgb, sizeof rgb, "%.7s", accent);
        color = rgb;
    }
    snprintf(css, sizeof css, "* { %s color:%s; %s }", size, color,
             dark ? "background-image:none; background-color:#292929;" : "");
    gtk_css_provider_load_from_data(c->css, css, -1, NULL);
    if (c->kind == BUTTON || c->kind == CHECK)
        gtk_button_set_label(w, label);
    if (c->kind == ENTRY)
        gtk_entry_set_placeholder_text(w, hint);
    if (value)
        switch (c->kind) {
        case ENTRY:
            if (strcmp(gtk_entry_get_text(w), value))
                gtk_entry_set_text(w, value);
            break;
        case TEXT:
            gtk_text_buffer_set_text(gtk_text_view_get_buffer(w), value, -1);
            break;
        case CHECK:
            gtk_toggle_button_set_active(w, !strcmp(value, "true"));
            break;
        case SWITCH:
            gtk_switch_set_active(w, !strcmp(value, "true"));
            break;
        case SLIDER:
            gtk_range_set_value(w, g_ascii_strtod(value, NULL));
            break;
        case PROGRESS:
            gtk_progress_bar_set_fraction(w, g_ascii_strtod(value, NULL));
            break;
        case COMBO:
            gtk_combo_box_set_active(w, atoi(value));
            break;
        case CLOCK: {
            unsigned h, m;
            if (sscanf(value, "%u:%u", &h, &m) == 2) {
                gtk_spin_button_set_value(c->hour, h);
                gtk_spin_button_set_value(c->minute, m);
            }
            break;
        }
        case DATE:
            gtk_button_set_label(w, *value ? value : "Choose date");
            w = c->calendar;
            // fall through
        case CALENDAR: {
            unsigned y, m, d;
            if (sscanf(value, "%u-%u-%u", &y, &m, &d) == 3) {
                gtk_calendar_select_month(w, m - 1, y);
                gtk_calendar_select_day(w, d);
            }
            break;
        }
        default:
            break;
        }
    c->updating = 0;
}
void gn_place(Control *c, int x, int y, int w, int h, int dx, int dy, int width, int height) {
    if (!w || !h) {
        if (c->dialog)
            gtk_widget_hide(c->dialog);
        gtk_widget_hide(c->window);
        XUnmapWindow(c->display, c->clip);
    } else {
        int scale = gtk_widget_get_scale_factor(c->window);
        XMoveResizeWindow(c->display, c->clip, x, y, w, h);
        XMapWindow(c->display, c->clip);
        gtk_window_resize(c->window, (width + scale - 1) / scale, (height + scale - 1) / scale);
        gtk_widget_show_all(c->window);
        XMoveResizeWindow(c->display, c->xid, dx, dy, width, height);
    }
    XFlush(c->display);
}
uintptr_t gn_handle(Control *c) { return (uintptr_t)c->widget; }
void gn_close(Control *c) {
    c->updating = 1;
    if (c->dialog)
        gtk_widget_destroy(c->dialog);
    gtk_widget_destroy(c->window);
    XDestroyWindow(c->display, c->clip);
    XFlush(c->display);
    g_object_unref(c->css);
    free(c);
}
