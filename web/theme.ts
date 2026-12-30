// The inline script in index.html sets the mode before the first paint.
const root = document.documentElement;
const toggle = document.querySelector<HTMLButtonElement>("#theme")!;
const system = matchMedia("(prefers-color-scheme: light)");
const preferred = () => (system.matches ? "light" : "dark");
const other = () => (root.dataset.theme === "light" ? "dark" : "light");

function show(theme: string) {
  root.dataset.theme = theme;
  toggle.textContent = other();
  toggle.ariaLabel = `Use ${other()} mode`;
}

show(root.dataset.theme!);
// Access to localStorage throws when the browser blocks storage.
toggle.onclick = () => {
  show(other());
  try {
    // The system mode needs no stored choice: follow the system again.
    if (root.dataset.theme === preferred()) localStorage.removeItem("theme");
    else localStorage.theme = root.dataset.theme;
  } catch {}
};
system.onchange = () => {
  try {
    if (localStorage.theme) return;
  } catch {}
  show(preferred());
};
