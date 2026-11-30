(function () {
  try {
    var pref = localStorage.getItem("ateam.theme") || "light";
    var dark = window.matchMedia("(prefers-color-scheme: dark)").matches;
    var theme = pref === "system" ? (dark ? "graphite" : "cream") : pref;
    var isDark = theme === "dark" || theme === "ink" || theme === "graphite";
    document.documentElement.dataset.theme = theme;
    document.documentElement.classList.toggle("dark", isDark);
    document.documentElement.style.colorScheme = isDark ? "dark" : "light";

    var raw = localStorage.getItem("ateam.background");
    var bg = raw ? JSON.parse(raw) : null;
    if (bg && typeof bg.path === "string" && bg.path) {
      var root = document.documentElement;
      root.dataset.chatBg = "true";
      root.style.setProperty("--ateam-bg-image", 'url("' + bg.path + '")');
      root.style.setProperty("--ateam-bg-dim", String(bg.dim));
      root.style.setProperty("--ateam-bg-blur", bg.blur + "px");
    }
  } catch (e) {}
})();
