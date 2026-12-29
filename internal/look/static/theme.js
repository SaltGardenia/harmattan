"use strict";
// Runs before the page is drawn, so a chosen theme never flashes.
document.documentElement.classList.add("js");
try { const t = sessionStorage.getItem("harmattan-theme") || localStorage.getItem("harmattan-theme"); if (t === "light" || t === "dark") document.documentElement.dataset.theme = t; } catch { /* private window */ }
