const cookie = document.cookie
  .split(";")
  .map((item) => item.trim())
  .find((item) => item.startsWith("hidropedia-theme="));
const preference = cookie?.slice("hidropedia-theme=".length);
const theme =
  preference === "light" || preference === "dark"
    ? preference
    : window.matchMedia("(prefers-color-scheme: dark)").matches
      ? "dark"
      : "light";

document.documentElement.dataset.theme = theme;
document.documentElement.style.colorScheme = theme;
