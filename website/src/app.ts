const $ = (id: string) => document.getElementById(id)!;
const ko = document.documentElement.lang === "ko";
const language = document.querySelector<HTMLAnchorElement>(".language")!;
function updateLanguageLink() {
  const url = new URL(language.href);
  url.search = location.search;
  url.searchParams.set("lang", language.hreflang);
  url.hash = location.hash;
  language.href = url.href;
}
updateLanguageLink();
addEventListener("hashchange", updateLanguageLink);

const menu = $("menu");
const nav = $("navigation");
function toggleMenu(open: boolean) {
  menu.setAttribute("aria-expanded", String(open));
}
menu.onclick = () => toggleMenu(menu.getAttribute("aria-expanded") !== "true");
document.addEventListener("keydown", (event) => {
  if (event.key === "Escape" && menu.getAttribute("aria-expanded") === "true") {
    toggleMenu(false);
    menu.focus();
  }
});
document.addEventListener("click", (event) => {
  if (!menu.contains(event.target as Node)) toggleMenu(false);
});
nav.addEventListener("focusout", (event) => {
  if (!nav.contains(event.relatedTarget as Node) && event.relatedTarget !== menu) toggleMenu(false);
});

const motion = matchMedia("(prefers-reduced-motion: reduce)");
export const state = { work: false, guard: false, paused: motion.matches };
const redraw = (action = "") =>
  window.dispatchEvent(new CustomEvent("scenechange", { detail: action }));
const world = $("world");
let started = false;
let feedback: Animation | undefined;
function controls() {
  if (state.paused) feedback?.cancel();
  if (!started && !state.paused) {
    started = true;

    import("./scene")
      .then((m) => m.mount(world, state, progress))
      .catch(() => {
        $("motion").hidden = true;
      });
  }

  const label = state.paused
    ? ko
      ? "애니메이션 재생"
      : "Play animation"
    : ko
      ? "애니메이션 일시정지"
      : "Pause animation";
  $("motion").setAttribute("aria-label", label);
  $("motion").title = label;
  $("motion")
    .querySelector("path")!
    .setAttribute("d", state.paused ? "M7 5l11 7-11 7Z" : "M8 5v14m8-14v14");
  redraw();
}
controls();
$("motion").onclick = () => {
  state.paused = !state.paused;
  controls();
};
motion.onchange = () => {
  state.paused = motion.matches;
  controls();
};
function simulate(action: string) {
  if (action === "switch") state.work = !state.work;
  state.guard = action === "guard";
  const { work, guard } = state;
  const path = work ? "api" : "garden";
  $("path").textContent = "~/" + path;
  $("switch").textContent = "cd ../" + (work ? "garden" : "api");
  $("command").textContent =
    "$ " +
    (action === "switch" ? "cd ../" + path + " && " : "") +
    (guard ? $("guard").textContent : "ghp whoami");
  $("result").textContent = guard
    ? "ghplus: GitHub login mismatch"
    : work
      ? "work → github.com/alice-work"
      : "personal → github.com/alice";
  $("demo").style.setProperty(
    "--accent",
    guard ? "#ff998f" : work ? "var(--purple)" : "var(--green)",
  );
  world.classList.toggle("is-work", work);
  world.classList.toggle("blocked", guard);
  feedback?.cancel();
  if (!state.paused && !$("motion").hidden) {
    feedback = $("result").animate(
      guard
        ? { translate: ["0", "-5px", "4px", "-2px", "0"] }
        : { translate: ["0 6px", "0"], opacity: [0.8, 1] },
      { duration: guard ? 300 : 380, easing: "ease-out" },
    );
  }
  redraw(action);
}
for (const action of ["who", "guard", "switch"]) $(action).onclick = () => simulate(action);
let timeout: number;
for (const button of document.querySelectorAll<HTMLButtonElement>("[data-copy]")) {
  button.onclick = async () => {
    const value = button.dataset.copy!;
    try {
      await navigator.clipboard.writeText(value);
      $("toast").textContent = ko ? "설치 명령을 복사했습니다" : "Install command copied";
      clearTimeout(timeout);
      timeout = window.setTimeout(() => {
        $("toast").textContent = "";
      }, 1900);
    } catch {
      window.prompt(ko ? "명령 복사" : "Copy this command", value);
    }
  };
}
const intro = document.querySelector<HTMLElement>(".intro")!;
const mark = $("mark");
export function progress() {
  return Math.min(1, Math.max(0, scrollY / $("demo").offsetTop));
}
function scroll() {
  const p = progress();
  $("world").parentElement!.style.setProperty("--shade", String(Math.min(1, p * 1.5)));
  mark.style.opacity = String(Math.max(0, 1 - p * 2.6));
  world.classList.toggle("focused", p > 0.5);
  intro.style.opacity = String(Math.max(0, Math.min(1, 1.65 - p * 2.6)));
}
scroll();
addEventListener("scroll", scroll, { passive: true });
addEventListener("resize", scroll);
