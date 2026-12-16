package webview

/*
#include <jni.h>
*/
import "C"

import (
	"errors"
	"image"
	_ "net" // gogio adds INTERNET when the app uses networking.
	"unsafe"

	"gioui.org/app"
	"git.wow.st/gmp/jni"
	"github.com/xmhrnx/giode/v2/internal/platform"
)

//go:generate javac --release 8 -classpath $ANDROID_HOME/platforms/android-35/android.jar -d $TEMP/giode_webview/classes GiodeWebView.java
//go:generate jar --create --date=2025-01-01T00:00:00Z --file webview_android.jar -C $TEMP/giode_webview/classes .

type androidView struct {
	host platform.Host
	id   uint64
	obj  jni.Object
}

func (v *androidView) run(f func(jni.Env) error) error {
	var err error
	v.host.RunOnWindow(func() {
		err = jni.Do(jni.JVMFor(app.JavaVM()), f)
	})
	return err
}

func newDriver(h platform.Host, emit func(event)) (driver, error) {
	view := h.NativeHandle()
	if view == 0 {
		return nil, platform.ErrNotSupported
	}
	v := &androidView{host: h, id: listen(emit)}
	err := v.run(func(env jni.Env) error {
		loader := jni.ClassLoaderFor(env, jni.Object(app.AppContext()))
		cls, err := jni.LoadClass(env, loader, "org/giode/webview/GiodeWebView")
		if err != nil {
			return err
		}
		init := jni.GetMethodID(env, cls, "<init>", "(Landroid/view/View;J)V")
		obj, err := jni.NewObject(env, cls, init, jni.Value(view), jni.Value(v.id))
		if err != nil {
			return err
		}
		v.obj = jni.NewGlobalRef(env, obj)
		return nil
	})
	if err != nil {
		listeners.Delete(v.id)
		return nil, err
	}
	return v, nil
}

func (v *androidView) call(env jni.Env, name, signature string, args ...jni.Value) error {
	method := jni.GetMethodID(env, jni.GetObjectClass(env, v.obj), name, signature)
	return jni.CallVoidMethod(env, v.obj, method, args...)
}

func (v *androidView) place(r image.Rectangle, _ float32) {
	err := v.run(func(env jni.Env) error {
		return v.call(env, "place", "(IIII)V", jni.Value(r.Min.X), jni.Value(r.Min.Y), jni.Value(r.Dx()), jni.Value(r.Dy()))
	})
	if err != nil {
		notify(v.id, event{err: err})
	}
}

func (v *androidView) command(op action, value string) error {
	return v.run(func(env jni.Env) error {
		return v.call(env, "command", "(ILjava/lang/String;)V", jni.Value(op), jni.Value(jni.JavaString(env, value)))
	})
}

func (v *androidView) close() {
	listeners.Delete(v.id)
	_ = v.run(func(env jni.Env) error {
		defer jni.DeleteGlobalRef(env, v.obj)
		return v.call(env, "close", "()V")
	})
}

//export Java_org_giode_webview_GiodeWebView_event
func Java_org_giode_webview_GiodeWebView_event(env *C.JNIEnv, _ C.jclass, id C.jlong, kind C.jint, text C.jstring) {
	value := jni.GoString(jni.EnvFor(uintptr(unsafe.Pointer(env))), jni.String(text))
	e := event{url: value, loaded: kind == 1}
	if kind == 2 {
		e.err = errors.New(value)
	}
	notify(uint64(id), e)
}
