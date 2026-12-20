import * as T from "three";
import { gsap } from "gsap";
import { finale } from "./finale";
import { makeMark } from "./mark";
import { buildIsland } from "./islands";

export function mount(
  el: HTMLElement,
  state: { work: boolean; guard: boolean; paused: boolean },
  progress: () => number,
) {
  const renderer = new T.WebGLRenderer({
    alpha: true,
    antialias: true,
    powerPreference: "low-power",
  });
  const scene = new T.Scene();
  const camera = new T.OrthographicCamera(-1, 1, 1, -1, 0.1, 5000);
  camera.position.z = 2500;
  const islands = [buildIsland(false), buildIsland(true)];
  const sun = new T.DirectionalLight("#fff7eb", 2.2);
  sun.position.set(-0.5, 1, 0.57);
  const rim = new T.DirectionalLight("#b99bff", 1.6);
  rim.position.set(0.4, 0.2, -1);
  scene.add(
    ...islands.map(({ group }) => group),
    sun,
    rim,
    new T.HemisphereLight("#fff8ff", "#7651c9", 1.75),
  );
  const shield = new T.Mesh(
    new T.IcosahedronGeometry(1, 2),
    new T.MeshBasicMaterial({ color: "#ff685e", wireframe: true, transparent: true, opacity: 0.5 }),
  );
  scene.add(shield);
  const meteor = new T.InstancedMesh(
    new T.PlaneGeometry(),
    new T.MeshBasicMaterial({ transparent: true, depthWrite: false }),
    18,
  );
  for (let i = 0; i < meteor.count; i++) {
    const size = 4 * (1 - i / meteor.count);
    meteor.setMatrixAt(i, new T.Matrix4().makeScale(size, size, 1).setPosition(i * 4, i * 2, 0));
    meteor.setColorAt(
      i,
      new T.Color(i < 2 ? "#fffefa" : "#bda7ff").multiplyScalar((size / 4) ** 2),
    );
  }
  scene.add(meteor);
  let reactionStart = -Infinity;
  const hover = { x: 0, y: 0 };
  const pose = { shift: Number(state.work) };
  const mark = document.getElementById("mark")!;
  const { mesh, arrange, cells } = makeMark();
  finale(cells, state);
  scene.add(mesh);
  let spread = -1;
  let w = 0,
    h = 0,
    time = 0,
    frame = 0,
    visible = true,
    last = 0;
  const resize = () => {
    w = el.clientWidth;
    h = el.clientHeight;
    renderer.setPixelRatio(Math.min(window.devicePixelRatio, w < 780 ? 1.5 : 2));
    renderer.setSize(w, h, false);
    Object.assign(camera, { left: -w / 2, right: w / 2, top: h / 2, bottom: -h / 2 });
    camera.updateProjectionMatrix();
  };
  const render = () => {
    const mobile = w <= 780;
    const u = progress(),
      p = state.paused ? Number(u > 0.5) : u * u * (3 - 2 * u);
    const mix = (a: number, b: number) => a + (b - a) * p;
    let px = 0,
      py = 0,
      scale = 1;
    const flight = (time + 5.5) % 8;
    meteor.visible = !state.paused && u < 0.3 && flight < 1;
    if (meteor.visible) {
      const side = Math.floor((time + 5.5) / 8) % 2;
      const distance = Math.min(w * 0.26, 360);
      meteor.position.set(
        w * (side ? -0.16 : 0.41) - distance * flight,
        h * 0.38 - (distance * flight) / 2,
        -900,
      );
      meteor.material.opacity = Math.sin(Math.PI * flight) * (1 - u / 0.3);
    }
    const elapsed = time - reactionStart;
    const t = Math.min(1, Math.max(0, elapsed / 0.52));
    const hop = 4 * t * (1 - t);
    islands.forEach(({ group: obj, robot }, i) => {
      const active = i === Number(state.work);
      robot.position.y = active && !state.guard ? hop * 1.65 : 0;
      robot.position.x = active && state.guard ? Math.sin(t * Math.PI * 6) * hop * 0.33 : 0;
      const dir = i === 0 ? -1 : 1;
      const step = i - pose.shift;
      const side = dir * w * (mobile ? 0.29 : 0.392);
      const startScale = mobile ? Math.min(w * 0.026, h * 0.0108) : Math.min(w * 0.0164, h * 0.031);
      const endScale = mobile ? Math.min(w * 0.039, h * 0.013) : Math.min(w * 0.022, h * 0.034);
      const x = mix(side, (mobile ? 0 : -0.26) * w + step * w * 1.1);
      const y = mix(h * (mobile ? -0.29 : -0.065), h * (mobile ? 0.272 : 0));
      const s = mix(startScale, endScale);
      obj.position.set(
        x + hover.x * 6,
        y + Math.sin(time * 1.16 + i * 2) * s * 0.22 + hover.y * 4,
        0,
      );

      obj.rotation.set(
        0.34 + hover.y * 0.03,
        -dir * 0.41 + hover.x * 0.105 + Math.sin(time * 0.58 + i) * 0.04 + step * p * 0.45,
        0,
        "XYZ",
      );
      obj.scale.setScalar(s);
      if (active) {
        px = x;
        py = y;
        scale = s;
      }
    });
    shield.visible = state.guard && p > 0.55;
    shield.position.set(px, py, 0);
    shield.scale.setScalar(scale * 11.5 * (1 - (1 - t) ** 4 + hop * 0.08));
    shield.rotation.y = time * 0.27;
    const amount = state.paused ? 0 : Math.min(1, u * 2.4);
    if (amount !== spread) {
      arrange(amount);
      spread = amount;
    }
    mesh.visible = u < 0.43;
    mesh.material.opacity = Math.max(0, 1 - u * 2.35);

    const size = mark.offsetWidth / 41;
    mesh.scale.setScalar(size * (1 + amount * 0.6));
    mesh.position.set(0, h / 2 - mark.offsetTop + Math.sin(time * 1.4) * size * 0.48, 400);
    mesh.rotation.set(-0.32 - hover.y * 0.115, hover.x * 0.21 + Math.sin(time * 0.68) * 0.1, 0);
    renderer.render(scene, camera);
  };
  function tick(now: number) {
    frame = 0;
    if (!visible || document.hidden) return;
    if (!state.paused && now - last < 31) {
      start();
      return;
    }
    if (!state.paused) time += Math.min(55, now - last) / 1000;
    last = now;
    render();
    if (!state.paused) start();
  }
  function start() {
    if (visible && !frame) frame = requestAnimationFrame(tick);
  }
  resize();
  render();
  el.append(renderer.domElement);
  el.classList.add("rendered");
  renderer.domElement.addEventListener("webglcontextlost", () => {
    visible = false;
    el.classList.remove("rendered");
  });
  renderer.domElement.addEventListener("webglcontextrestored", () => {
    visible = true;
    el.classList.add("rendered");
    start();
  });
  addEventListener("resize", () => {
    resize();
    start();
  });
  addEventListener("scroll", start, { passive: true });
  addEventListener("pointermove", (e) => {
    if (state.paused || e.pointerType === "touch" || !visible) return;
    gsap.to(hover, {
      x: (2 * e.clientX) / w - 1,
      y: 1 - (2 * e.clientY) / h,
      duration: 0.6,
      overwrite: true,
    });
  });
  addEventListener("scenechange", (event) => {
    const action = (event as CustomEvent<string>).detail;
    reactionStart = state.paused || !action ? -Infinity : time + (action === "switch" ? 0.55 : 0);
    if (state.paused) gsap.killTweensOf(hover);
    if (action === "switch" || state.paused)
      gsap.to(pose, {
        shift: Number(state.work),
        duration: state.paused ? 0 : 0.85,
        ease: "power3.inOut",
        overwrite: true,
        onUpdate: start,
      });
    start();
  });
  document.addEventListener("visibilitychange", start);
  new IntersectionObserver(([e]) => {
    visible = e.isIntersecting;
    start();
  }).observe(el);
  start();
}
