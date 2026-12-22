package org.giode.update;

import android.content.Context;
import android.content.Intent;
import android.content.pm.PackageInfo;
import android.content.pm.PackageManager;
import android.net.Uri;
import java.io.File;
import java.io.FileInputStream;
import java.io.FileOutputStream;
import java.util.Arrays;

// Included in standalone APKs only. Android retains the final approval.
public final class DirectAPK {
    public static boolean update(Context ctx, String path) {
        try {
            String id = ctx.getPackageName();
            PackageManager pm = ctx.getPackageManager();
            String installer = pm.getInstallerPackageName(id);
            if (installer != null && !installer.equals(id) &&
                !installer.equals("com.android.packageinstaller") &&
                !installer.equals("com.google.android.packageinstaller") &&
                !installer.equals("com.android.shell")) return false;
            if (path.isEmpty()) return true;

            PackageInfo current = pm.getPackageInfo(id, PackageManager.GET_SIGNATURES);
            PackageInfo next = pm.getPackageArchiveInfo(path, PackageManager.GET_SIGNATURES);
            if (next == null || !id.equals(next.packageName) || current.signatures == null ||
                !Arrays.equals(current.signatures, next.signatures) ||
                next.versionCode <= current.versionCode) return false;

            // Keep one private copy until the installer has read it.
            File apk = new File(ctx.getCacheDir(), "giode-update.apk");
            try (FileInputStream in = new FileInputStream(path);
                 FileOutputStream out = new FileOutputStream(apk)) {
                byte[] buffer = new byte[65536];
                for (int n; (n = in.read(buffer)) > 0;) out.write(buffer, 0, n);
            }
            Uri uri = new Uri.Builder().scheme("content").authority(id + ".giode.files")
                .path("/f" + apk.getAbsolutePath()).build();
            Intent intent = new Intent(Intent.ACTION_INSTALL_PACKAGE, uri);
            intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK | Intent.FLAG_GRANT_READ_URI_PERMISSION);
            ctx.startActivity(intent);
            return true;
        } catch (Exception e) {
            android.util.Log.w("Update", "Package installation unavailable", e);
            return false;
        }
    }
}
