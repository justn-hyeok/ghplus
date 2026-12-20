// Gather the pixels from the two sides of the page as the install block enters view.
export function finale(
  cells: { x: number; y: number; green: boolean }[],
  state: { paused: boolean },
) {
  const end = document.getElementById("endmark")!;
  const canvas = document.createElement("canvas");
  canvas.className = "finale";
  canvas.setAttribute("aria-hidden", "true");
  const ctx = canvas.getContext("2d")!;
  end.after(canvas);
  function draw() {
    const y = end.getBoundingClientRect().top;
    const u = Math.min(1, Math.max(0, (innerHeight - y) / Math.min(360, innerHeight * 0.48)));
    const active = !state.paused && u > 0 && u < 1;
    end.style.visibility = active ? "hidden" : "";
    canvas.hidden = !active;
    if (!active) return;
    const w = canvas.clientWidth;
    const h = canvas.clientHeight;
    canvas.width = w * 2;
    canvas.height = h * 2;
    ctx.scale(2, 2);
    const unit = end.offsetWidth / 41;
    cells.forEach(({ x, y, green }, i) => {
      const side = i % 2 ? 1 : -1;
      const t = 1 - Math.min(1, u * (1 + 0.25 * Math.sin(i) ** 2));
      ctx.globalAlpha = Math.min(1, u * 3);
      ctx.fillStyle = green
        ? "#bdff72"
        : t > 0.19 && side === 1
          ? "#c4a1ff"
          : t > 0.19
            ? "#bdff72"
            : "#fffcef";
      ctx.fillRect(
        w * 0.5 + x * unit + side * t * t * w * 0.46,
        h * 0.5 + y * unit + Math.sin(i * 71) * t * h * 0.47,
        unit + 0.3,
        unit + 0.3,
      );
    });
  }
  addEventListener("scroll", draw, { passive: true });
  addEventListener("resize", draw);
  addEventListener("scenechange", draw);
  draw();
}
