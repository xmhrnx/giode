// Keep the current page and section when following the version link.
const versionLink = document.getElementById("other-docs-version");
function updateVersionLink() { versionLink.hash = location.hash; }
window.addEventListener("hashchange", updateVersionLink);
updateVersionLink();
