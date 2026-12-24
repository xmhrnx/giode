// A Wayland compositor for the HDR tests: it shows nothing, and prints
// what each frame of the one window holds, as its buffer's format, the
// color space the surface was given, and values of a few pixels.
//
//	compositor <socket> linear|scrgb|none float|8bit
//
// It takes "display <reference> <peak>" on its standard input, for the
// display's brightness changing.
#define _GNU_SOURCE
#include <math.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>
#include <wayland-server.h>

#define ABGR16F 0x48344241
#define XBGR16F 0x48344258

extern const struct wl_interface xdg_wm_base_interface;
extern const struct wl_interface wp_color_manager_v1_interface;

static struct wl_display *display;
static const char *mode;
static uint32_t reference = 200, peak = 1000;
static struct wl_resource *feedback;

// A surface's or an image description's color space.
enum { NONE, LINEAR, SCRGB, DISPLAY };
struct description { int space; uint32_t max, reference, peak, tf, primaries, target_primaries; };

struct surface {
	struct wl_resource *buffer, *frames[64], *xdg;
	int nframes, is_window, pending_set, configured;
	struct description pending, current;
};

static float half(uint16_t h) {
	int e = (h >> 10) & 31, m = h & 1023;
	float f = e == 0 ? ldexpf(m, -24) : e == 31 ? INFINITY : ldexpf(m + 1024, e - 25);
	return h & 0x8000 ? -f : f;
}

static void pixel(struct wl_shm_buffer *b, int x, int y) {
	uint8_t *p = (uint8_t *)wl_shm_buffer_get_data(b) + y * wl_shm_buffer_get_stride(b);
	uint32_t f = wl_shm_buffer_get_format(b);
	if (f == ABGR16F || f == XBGR16F) {
		uint16_t *c = (uint16_t *)p + 4 * x;
		printf(" %.4f,%.4f,%.4f", half(c[0]), half(c[1]), half(c[2]));
	} else {
		p += 4 * x;
		printf(" %d,%d,%d", p[2], p[1], p[0]);
	}
}

static void destroy(struct wl_resource *r) { wl_resource_destroy(r); }

static struct wl_resource *make(struct wl_client *c, const struct wl_interface *i, int version, uint32_t id, wl_dispatcher_func_t f, void *data) {
	struct wl_resource *r = wl_resource_create(c, i, version, id);
	wl_resource_set_dispatcher(r, f, NULL, data, NULL);
	return r;
}

// Requests are told apart by their names.
#define REQUEST(n) (strcmp(msg->name, n) == 0)
#define ARGS const void *impl, void *target, uint32_t op, const struct wl_message *msg, union wl_argument *a

static int ignore(ARGS) {
	if (REQUEST("destroy") || REQUEST("release")) destroy(target);
	return 0;
}

static void commit(struct surface *s) {
	if (s->xdg && !s->configured) {
		s->configured = 1;
		struct wl_array states;
		wl_array_init(&states);
		struct wl_resource *top = wl_resource_get_user_data(s->xdg);
		if (top) wl_resource_post_event(top, 0, 0, 0, &states);
		wl_resource_post_event(s->xdg, 0, 1);
	}
	if (s->pending_set) s->current = s->pending, s->pending_set = 0;
	if (s->buffer) {
		struct wl_shm_buffer *b = wl_shm_buffer_get(s->buffer);
		if (s->is_window && b) {
			uint32_t f = wl_shm_buffer_get_format(b);
			int w = wl_shm_buffer_get_width(b), h = wl_shm_buffer_get_height(b), stride = wl_shm_buffer_get_stride(b);
			wl_shm_buffer_begin_access(b);
			printf("frame %s", f == ABGR16F || f == XBGR16F ? "float" : f <= 1 ? "8bit" : "other");
			struct description *d = &s->current;
			printf(" %s", d->space == LINEAR ? "linear" : d->space == SCRGB ? "scrgb" : "none");
			// The top left quarter is the UI's white, the right one its
			// gray, the bottom half the underlay's.
			pixel(b, w / 4, h / 4);
			pixel(b, 3 * w / 4, h / 4);
			pixel(b, w / 2, 3 * h / 4);
			uint64_t hash = 14695981039346656037u;
			uint8_t *p = wl_shm_buffer_get_data(b);
			for (int i = 0; i < stride * h; i++) hash = (hash ^ (f == 1 && i % 4 == 3 ? 255 : p[i])) * 1099511628211u;
			wl_shm_buffer_end_access(b);
			printf(" %016llx peak=%u\n", (unsigned long long)hash, d->peak);
			fflush(stdout);
		}
		wl_resource_post_event(s->buffer, 0);
		s->buffer = NULL;
	}
	for (int i = 0; i < s->nframes; i++) {
		wl_resource_post_event(s->frames[i], 0, 0);
		wl_resource_destroy(s->frames[i]);
	}
	s->nframes = 0;
}

static int on_surface(ARGS) {
	struct surface *s = wl_resource_get_user_data(target);
	if (REQUEST("attach")) s->buffer = (struct wl_resource *)a[0].o;
	else if (REQUEST("frame")) s->frames[s->nframes++] = wl_resource_create(wl_resource_get_client(target), &wl_callback_interface, 1, a[0].n);
	else if (REQUEST("commit")) commit(s);
	else return ignore(impl, target, op, msg, a);
	return 0;
}

static int on_compositor(ARGS) {
	struct wl_client *c = wl_resource_get_client(target);
	if (REQUEST("create_surface")) make(c, &wl_surface_interface, wl_resource_get_version(target), a[0].n, on_surface, calloc(1, sizeof(struct surface)));
	else make(c, &wl_region_interface, 1, a[0].n, ignore, NULL);
	return 0;
}

static int on_xdg_surface(ARGS) {
	if (!REQUEST("get_toplevel")) return ignore(impl, target, op, msg, a);
	wl_resource_set_user_data(target, make(wl_resource_get_client(target), msg->types[0], 1, a[0].n, ignore, NULL));
	return 0;
}

static int on_wm_base(ARGS) {
	struct wl_client *c = wl_resource_get_client(target);
	if (REQUEST("get_xdg_surface")) {
		struct surface *s = wl_resource_get_user_data((struct wl_resource *)a[1].o);
		s->is_window = 1;
		s->xdg = make(c, msg->types[0], 1, a[0].n, on_xdg_surface, NULL);
	} else if (REQUEST("create_positioner")) make(c, msg->types[0], 1, a[0].n, ignore, NULL);
	else return ignore(impl, target, op, msg, a);
	return 0;
}

static int on_description(ARGS) {
	struct description *d = wl_resource_get_user_data(target);
	if (!REQUEST("get_information")) return ignore(impl, target, op, msg, a);
	struct wl_resource *i = wl_resource_create(wl_resource_get_client(target), msg->types[0], 1, a[0].n);
	// BT.2020 as the target; done, icc_file, primaries, primaries_named,
	// tf_power, tf_named, luminances, target_primaries, target_luminance.
	wl_resource_post_event(i, 5, 11);
	wl_resource_post_event(i, 6, 50, 10000, d->reference);
	wl_resource_post_event(i, 7, 708000, 292000, 170000, 797000, 131000, 46000, 312700, 329000);
	wl_resource_post_event(i, 8, 50, d->peak);
	wl_resource_post_event(i, 0);
	wl_resource_destroy(i);
	return 0;
}

static struct wl_resource *describe(struct wl_resource *from, const struct wl_interface *i, uint32_t id, struct description d) {
	struct description *p = malloc(sizeof *p);
	*p = d;
	struct wl_resource *r = make(wl_resource_get_client(from), i, 1, id, on_description, p);
	wl_resource_post_event(r, 1, 1);
	return r;
}

static int on_params(ARGS) {
	struct description *d = wl_resource_get_user_data(target);
	if (REQUEST("set_tf_named")) d->tf = a[0].u;
	else if (REQUEST("set_primaries_named")) d->primaries = a[0].u;
	else if (REQUEST("set_luminances")) d->max = a[1].u, d->reference = a[2].u;
	else if (REQUEST("set_mastering_display_primaries")) d->target_primaries = a[0].i;
	else if (REQUEST("set_mastering_luminance")) d->peak = a[1].u;
	else if (REQUEST("create")) {
		// Extended linear sRGB, with 1.0 at SDR white.
		d->space = d->tf == 5 && d->primaries == 1 && d->max == d->reference && d->target_primaries == 708000 ? LINEAR : NONE;
		describe(target, msg->types[0], a[0].n, *d);
		wl_resource_destroy(target);
	}
	return 0;
}

static int on_feedback(ARGS) {
	if (REQUEST("destroy")) {
		feedback = NULL;
		return ignore(impl, target, op, msg, a);
	}
	describe(target, msg->types[0], a[0].n, (struct description){.space = DISPLAY, .reference = reference, .peak = peak});
	return 0;
}

static int on_color_surface(ARGS) {
	struct surface *s = wl_resource_get_user_data(target);
	s->pending_set = 1;
	s->pending = (struct description){0};
	if (REQUEST("set_image_description")) s->pending = *(struct description *)wl_resource_get_user_data((struct wl_resource *)a[0].o);
	else if (REQUEST("destroy")) destroy(target);
	return 0;
}

static int on_color(ARGS) {
	struct wl_client *c = wl_resource_get_client(target);
	if (REQUEST("get_surface")) make(c, msg->types[0], 1, a[0].n, on_color_surface, wl_resource_get_user_data((struct wl_resource *)a[1].o));
	else if (REQUEST("get_surface_feedback")) feedback = make(c, msg->types[0], 1, a[0].n, on_feedback, NULL);
	else if (REQUEST("create_parametric_creator")) make(c, msg->types[0], 1, a[0].n, on_params, calloc(1, sizeof(struct description)));
	else if (REQUEST("create_windows_scrgb")) describe(target, msg->types[0], a[0].n, (struct description){.space = SCRGB});
	else return ignore(impl, target, op, msg, a);
	return 0;
}

static void bind_compositor(struct wl_client *c, void *data, uint32_t version, uint32_t id) {
	make(c, &wl_compositor_interface, version, id, on_compositor, NULL);
}

static void bind_wm(struct wl_client *c, void *data, uint32_t version, uint32_t id) {
	make(c, &xdg_wm_base_interface, version, id, on_wm_base, NULL);
}

static void bind_output(struct wl_client *c, void *data, uint32_t version, uint32_t id) {
	struct wl_resource *r = make(c, &wl_output_interface, version, id, ignore, NULL);
	wl_resource_post_event(r, 0, 0, 0, 600, 340, 0, "test", "test", 0);
	wl_resource_post_event(r, 1, 1, 1920, 1080, 60000);
	wl_resource_post_event(r, 3, 1);
	wl_resource_post_event(r, 2);
}

static void bind_color(struct wl_client *c, void *data, uint32_t version, uint32_t id) {
	struct wl_resource *r = make(c, &wp_color_manager_v1_interface, version, id, on_color, NULL);
	int linear = strcmp(mode, "linear") == 0;
	wl_resource_post_event(r, 0, 0);
	wl_resource_post_event(r, 1, 1); // parametric
	for (int f = 4; linear && f <= 6; f++) wl_resource_post_event(r, 1, f);
	if (!linear) wl_resource_post_event(r, 1, 7);
	wl_resource_post_event(r, 2, 5);
	wl_resource_post_event(r, 3, 1);
	wl_resource_post_event(r, 4);
}

static int on_stdin(int fd, uint32_t mask, void *data) {
	char line[100];
	ssize_t n = read(fd, line, sizeof line - 1);
	if (n <= 0) {
		wl_display_terminate(display);
		return 0;
	}
	line[n] = 0;
	if (sscanf(line, "display %u %u", &reference, &peak) == 2 && feedback) wl_resource_post_event(feedback, 0, 2);
	return 0;
}

int main(int argc, char **argv) {
	mode = argv[2];
	display = wl_display_create();
	wl_display_init_shm(display);
	if (strcmp(argv[3], "float") == 0) {
		wl_display_add_shm_format(display, ABGR16F);
		wl_display_add_shm_format(display, XBGR16F);
	}
	wl_global_create(display, &wl_compositor_interface, 4, NULL, bind_compositor);
	wl_global_create(display, &xdg_wm_base_interface, 1, NULL, bind_wm);
	wl_global_create(display, &wl_output_interface, 2, NULL, bind_output);
	if (strcmp(mode, "none") != 0) wl_global_create(display, &wp_color_manager_v1_interface, 1, NULL, bind_color);
	if (wl_display_add_socket(display, argv[1]) != 0) return 1;
	wl_event_loop_add_fd(wl_display_get_event_loop(display), 0, WL_EVENT_READABLE, on_stdin, NULL);
	printf("ready\n");
	fflush(stdout);
	wl_display_run(display);
	return 0;
}
