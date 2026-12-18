package native

/*
#include <jni.h>
*/
import "C"

import (
	"encoding/json"
	"unsafe"

	"gioui.org/app"
	"git.wow.st/gmp/jni"
	"github.com/xmhrnx/giode/v2/internal/platform"
)

//go:generate javac --release 8 -classpath $ANDROID_HOME/platforms/android-35/android.jar -d $TEMP/giode_widgets/classes GiodeControl.java
//go:generate jar --create --date=2025-01-01T00:00:00Z --file widgets_android.jar -C $TEMP/giode_widgets/classes .

type androidControl struct {
	host platform.Host
	obj  jni.Object
}

func (d *androidControl) run(f func(jni.Env) error) error {
	var err error
	d.host.RunOnWindow(func() { err = jni.Do(jni.JVMFor(app.JavaVM()), f) })
	return err
}
func openDriver(h platform.Host, kind string, id uint64) (driver, error) {
	parent := h.NativeHandle()
	if parent == 0 || kind == "map" || kind == "segments" || kind == "pdf" {
		return nil, platform.ErrNotSupported
	}
	d := &androidControl{host: h}
	err := d.run(func(env jni.Env) error {
		loader := jni.ClassLoaderFor(env, jni.Object(app.AppContext()))
		cls, err := jni.LoadClass(env, loader, "org/giode/widgets/GiodeControl")
		if err != nil {
			return err
		}
		init := jni.GetMethodID(env, cls, "<init>", "(Landroid/view/View;JLjava/lang/String;)V")
		obj, err := jni.NewObject(env, cls, init, jni.Value(parent), jni.Value(id), jni.Value(jni.JavaString(env, kind)))
		if err != nil {
			return err
		}
		d.obj = jni.NewGlobalRef(env, obj)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return d, nil
}
func (d *androidControl) call(name, sig string, args ...jni.Value) error {
	return d.run(func(e jni.Env) error {
		m := jni.GetMethodID(e, jni.GetObjectClass(e, d.obj), name, sig)
		return jni.CallVoidMethod(e, d.obj, m, args...)
	})
}
func (d *androidControl) apply(p propertiesState, write bool) error {
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	var set jni.Value
	if write {
		set = 1
	}
	return d.run(func(e jni.Env) error {
		m := jni.GetMethodID(e, jni.GetObjectClass(e, d.obj), "apply", "(Ljava/lang/String;Z)V")
		return jni.CallVoidMethod(e, d.obj, m, jni.Value(jni.JavaString(e, string(data))), set)
	})
}
func (d *androidControl) place(b Bounds) {
	r, c := b.Frame, b.Clip
	offset := r.Min.Sub(c.Min)
	if err := d.call("place", "(IIIIIIII)V", jni.Value(c.Min.X), jni.Value(c.Min.Y), jni.Value(c.Dx()), jni.Value(c.Dy()),
		jni.Value(offset.X), jni.Value(offset.Y), jni.Value(r.Dx()), jni.Value(r.Dy())); err != nil {
		d.host.Logf(platform.Error, "native: %v", err)
	}
}
func (d *androidControl) focus() error { return d.call("focus", "()V") }
func (d *androidControl) handle(f func(uintptr)) error {
	return d.run(func(e jni.Env) error {
		m := jni.GetMethodID(e, jni.GetObjectClass(e, d.obj), "view", "()Landroid/view/View;")
		v, err := jni.CallObjectMethod(e, d.obj, m)
		if err == nil {
			f(uintptr(v))
		}
		return err
	})
}
func (d *androidControl) close() {
	_ = d.call("close", "()V")
	_ = d.run(func(e jni.Env) error { jni.DeleteGlobalRef(e, d.obj); return nil })
}

//export Java_org_giode_widgets_GiodeControl_event
func Java_org_giode_widgets_GiodeControl_event(env *C.JNIEnv, _ C.jclass, id C.jlong, text C.jstring) {
	e := jni.EnvFor(uintptr(unsafe.Pointer(env)))
	notify(uint64(id), jni.GoString(e, jni.String(text)))
}
