(() => {
  globalThis.giodeBrowser.login = (signal, authURL) => {
    const issuer = new URL(authURL);
    const redirect = new URL(issuer.searchParams.get("redirect_uri"));
    if (
      !isSecureContext ||
      (issuer.protocol !== "https:" && issuer.origin !== location.origin) ||
      redirect.origin !== location.origin ||
      !["https:", "http:"].includes(redirect.protocol)
    ) {
      throw new DOMException(
        "Sign-in requires a secure provider and a same-origin callback",
        "SecurityError",
      );
    }
    const popup = window.open("about:blank", "_blank", "popup,width=550,height=720");
    if (!popup) throw new DOMException("Sign-in popup blocked", "NotAllowedError");
    // Keep a reference to the popup without giving the provider access to us.
    popup.opener = null;
    popup.location.replace(issuer.href);
    return new Promise((resolve, reject) => {
      const timer = setInterval(() => {
        if (popup.closed) return cancel();
        let url;
        try {
          url = new URL(popup.location.href);
        } catch {
          return;
        } // still at provider
        if (url.origin !== redirect.origin || url.pathname !== redirect.pathname) return;
        if (!url.searchParams.has("code") && !url.searchParams.has("error")) return;
        cleanup();
        resolve(url.href); // services/auth verifies state and completes PKCE
      }, 100);
      function cleanup() {
        clearInterval(timer);
        signal.removeEventListener("abort", cancel);
        popup.close();
      }
      function cancel() {
        cleanup();
        reject(new DOMException("Sign-in canceled", "AbortError"));
      }
      signal.addEventListener("abort", cancel, { once: true });
    });
  };
})();
