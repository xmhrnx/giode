package org.giode.webview;

import android.graphics.Bitmap;
import android.view.View;
import android.view.ViewGroup;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.FrameLayout;

// This helper is packaged only when the app imports the Go webview package.
public final class GiodeWebView extends WebViewClient {
    private final WebView browser;
    private final long token;
    private boolean failed;

    private static native void event(long token, int kind, String text);

    public GiodeWebView(View host, long token) {
        this.token = token;
        browser = new WebView(host.getContext());
        browser.setVisibility(View.GONE);
        browser.getSettings().setAllowFileAccess(false);
        browser.getSettings().setAllowContentAccess(false);
        browser.getSettings().setJavaScriptEnabled(true);
        browser.getSettings().setDomStorageEnabled(true);
        browser.setWebViewClient(this);
        ((FrameLayout) host.getParent()).addView(browser, new FrameLayout.LayoutParams(1, 1));
    }

    public void place(int x, int y, int width, int height) {
        if (width == 0 || height == 0) {
            browser.setVisibility(View.GONE);
            return;
        }
        FrameLayout.LayoutParams p = new FrameLayout.LayoutParams(width, height);
        p.gravity = android.view.Gravity.TOP | android.view.Gravity.LEFT;
        p.leftMargin = x;
        p.topMargin = y;
        browser.setLayoutParams(p);
        browser.setVisibility(View.VISIBLE);
    }

    public void command(int op, String value) {
        switch (op) {
            case 0: browser.loadUrl(value); break;
            case 1: browser.loadDataWithBaseURL(null, value, "text/html", "UTF-8", null); break;
            case 2: browser.goBack(); break;
            case 3: browser.goForward(); break;
            case 4: browser.reload(); break;
            case 5: browser.stopLoading(); break;
        }
    }

    public void close() {
        browser.setWebViewClient(null);
        ViewGroup parent = (ViewGroup) browser.getParent();
        if (parent != null) parent.removeView(browser);
        browser.destroy();
    }

    @Override public void onPageStarted(WebView view, String url, Bitmap icon) {
        failed = false;
        event(token, 0, url);
    }
    @Override public void onPageFinished(WebView view, String url) {
        if (!failed) event(token, 1, url);
    }
    @Override public void onReceivedError(WebView view, int code, String description, String url) {
        failed = true;
        event(token, 2, description);
    }
}
