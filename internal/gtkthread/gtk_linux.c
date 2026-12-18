//go:build linux && !android && !nox11 && cgo

#include <stdint.h>
#include <dlfcn.h>
#include <stddef.h>
extern void giodeGTKJob(uintptr_t);
static void (*run)(void);
static unsigned (*idle)(int (*)(void *), void *);
const char *giode_gtk_start(void) {
    void *lib = dlopen("libgtk-3.so.0", RTLD_NOW | RTLD_LOCAL);
    if (!lib)
        return dlerror();
    void (*backends)(const char *) = dlsym(lib, "gdk_set_allowed_backends");
    int (*init)(int *, char ***) = dlsym(lib, "gtk_init_check");
    run = dlsym(lib, "gtk_main");
    idle = dlsym(lib, "g_idle_add");
    if (!backends || !init || !run || !idle)
        return "incompatible GTK 3";
    backends("x11");
    return init(NULL, NULL) ? NULL : "cannot open X11 display";
}
void giode_gtk_run(void) { run(); }
static int run_job(void *job) {
    giodeGTKJob((uintptr_t)job);
    return 0;
}
void giode_gtk_post(uintptr_t job) { idle(run_job, (void *)job); }
