const $ = (id: string) => document.getElementById(id)!;
const ko = document.documentElement.lang === "ko";
const motion = matchMedia("(prefers-reduced-motion: reduce)");
export const state = { work: false, guard: false, paused: motion.matches };
const redraw = () => window.dispatchEvent(new Event("scenechange"));
const world = $("world");
function controls() {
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
    (guard ? "ghp --expect-login " + (work ? "alice" : "alice-dev") + " whoami" : "ghp whoami");
  $("result").textContent = guard
    ? "ghplus: GitHub login mismatch"
    : work
      ? "work → github.com/alice-dev"
      : "personal → github.com/alice";
  $("demo").style.setProperty(
    "--accent",
    guard ? "#ff998f" : work ? "var(--purple)" : "var(--green)",
  );
  world.classList.toggle("is-work", work);
  world.classList.toggle("blocked", guard);
  redraw();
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
  return Math.min(1, Math.max(0, scrollY / $("demo").offsetHeight));
}
function scroll() {
  const p = progress();
  mark.style.opacity = String(Math.max(0, 1 - p * 2.6));
  world.classList.toggle("focused", p > 0.5);
  intro.style.opacity = String(Math.max(0, Math.min(1, 1.65 - p * 2.6)));
}
scroll();
addEventListener("scroll", scroll, { passive: true });
addEventListener("resize", scroll);
import("./scene")
  .then((m) => m.mount(world, state, progress))
  .catch(() => {
    $("motion").hidden = true;
  });
