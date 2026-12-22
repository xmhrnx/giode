package autoupdate

import (
	"context"
	"errors"

	"gioui.org/app"
	"git.wow.st/gmp/jni"
)

// Only the standalone APK contains this bridge. Play bundles never request
// install permission, including when the bundle is installed through adb.
func bridge(path string) bool {
	if app.JavaVM() == 0 || app.AppContext() == 0 {
		return false
	}
	var allowed bool
	err := jni.Do(jni.JVMFor(app.JavaVM()), func(env jni.Env) error {
		ctx := jni.Object(app.AppContext())
		cls, err := jni.LoadClass(env, jni.ClassLoaderFor(env, ctx), "org.giode.update.DirectAPK")
		if err != nil {
			return err
		}
		method := jni.GetStaticMethodID(env, cls, "update", "(Landroid/content/Context;Ljava/lang/String;)Z")
		allowed, err = jni.CallStaticBooleanMethod(env, cls, method, jni.Value(ctx), jni.Value(jni.JavaString(env, path)))
		return err
	})
	return err == nil && allowed
}

func managed(string) bool          { return !bridge("") }
func format(string, Config) string { return "apk" }
func install(_ context.Context, _ Config, _ release, _, path string) error {
	if !bridge(path) {
		return errors.New("Android rejected the package or installation request")
	}
	return nil
}
