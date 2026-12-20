import * as T from "three";

const cube = new T.BoxGeometry();
const material = new T.MeshLambertMaterial({ flatShading: true });

export function buildIsland(city: boolean) {
  const group = new T.Group();
  let seed = city ? 411 : 52;
  const random = () => (seed = (seed * 16807) % 2147483647) / 2147483647;
  const choose = (colors: string[]) => colors[Math.floor(random() * colors.length)];
  const blocks: { matrix: T.Matrix4; color: T.Color }[] = [];
  function block(x: number, y: number, z: number, w: number, h: number, d: number, c: string) {
    blocks.push({
      matrix: new T.Matrix4().makeScale(w, h, d).setPosition(x, y + h / 2, z),
      color: new T.Color(c),
    });
  }
  const stone = city
    ? ["#302656", "#463278", "#4a3979", "#211c42", "#241d4e"]
    : ["#30415d", "#222849", "#272647", "#3e4061", "#373457"];
  const grass = city
    ? ["#7962bc", "#876bcd", "#6650a7", "#9c78d7"]
    : ["#8cc547", "#a6d353", "#79b846", "#a4d54b"];
  const accent = city ? "#c190ff" : "#baff55";
  const dark = city ? "#463771" : "#3c7742";
  // Each outer column is a different length, giving the cliff a broken silhouette.
  for (let i = -9; i <= 9; i++)
    for (let j = -8; j <= 8; j++) {
      const dist = Math.hypot(i, j * 1.16);
      if (dist > 9.1 + random() * 0.78) continue;
      const top = dist < 7.3 ? 0 : Math.floor(random() * 3) * 0.32;
      const depth = Math.floor(3.5 + random() * 3 + (9 - dist) * 0.64);
      const coat = 1 + Math.floor(random() * 3);
      block(i, top - 0.58, j, 1, 0.58, 1, choose(grass));
      block(
        i,
        top - coat,
        j,
        1,
        coat - 0.58,
        1,
        city
          ? choose(["#5b4497", "#483386", "#8460cc"])
          : choose(["#40773c", "#406041", "#59843a"]),
      );
      block(i, -depth, j, 1, depth + top - coat, 1, choose(stone));
      if (dist > 6.5 && random() < 0.37) {
        block(i, -depth - 1.3, j, 0.7, 1.4, 0.72, choose(stone));
        if (random() < 0.4) block(i, -depth - 1.8, j, 0.4, 0.4, 0.4, accent);
      }
      if (!city && dist > 5 && random() < 0.46) {
        if (j >= 3 && (Math.abs(i + 1.5) < 1.5 || (i > 0 && i <= 4 && j <= 6))) continue;
        block(i, top, j, 0.12, 0.5, 0.13, dark);
        block(
          i,
          top + 0.48,
          j,
          0.32,
          0.28,
          0.29,
          choose(["#ffd97b", "#fffbe0", "#ff8ea9", "#96f384"]),
        );
      }
    }
  for (let i = 0; i < 12; i++) {
    const x = (random() < 0.5 ? -1 : 1) * (7 + random() * 3),
      y = -random() * 10 - 2,
      z = random() * 4 - 1,
      s = random() * 0.55 + 0.13;
    block(x, y, z, s, s, s, i % 4 ? choose(stone) : accent);
  }
  function pine(x: number, z: number, s: number) {
    block(x, 0, z, 0.55 * s, s * 2, 0.55 * s, "#644637");
    for (let l = 0; l < 6; l++) {
      const size = [4, 3, 3.5, 2.4, 1.7, 0.8][l] * s;
      const color = ["#115241", "#156641", "#258745", "#39a546", "#65bc48", "#9cd957"][l];
      block(x, (1.1 + l * 0.94) * s, z, size, s, size * 0.61, color);
      block(x, (1.1 + l * 0.94) * s + 0.01, z, size * 0.59, s, size, color);
    }
  }
  if (!city) {
    for (const [x, z, s] of [
      [-6, -2, 1.4],
      [-3, -5, 1.23],
      [1, -6, 1.53],
      [6, -4, 1.15],
      [7, 1, 0.86],
      [-7, 2, 0.81],
      [-5, 5, 0.5],
      [5, 4, 0.48],
    ])
      pine(x, z, s);
    // Timber cottage and stepped terracotta roof.
    block(-1, 0, 0.2, 6, 3.7, 4.8, "#f4c589");
    for (const x of [-3.9, 1.9])
      for (const z of [-2.2, 2.6]) block(x, 0, z, 0.35, 4, 0.36, "#754034");
    for (let i = 0; i < 6; i++) {
      block(-1, 3.6 + i * 0.59, 0.2, 7 - i * 1.16, 0.63, 5.7, "#ac5030");
      block(-1, 3.59 + i * 0.59, 3.02, 6 - i * 1.16, 0.61, 0.22, "#fac48d");
      for (const side of [-1, 1])
        block(
          -1 + side * (3.19 - i * 0.58),
          3.77 + i * 0.59,
          0.2,
          0.77,
          0.6,
          5.9,
          i % 2 ? "#ff9650" : "#f67842",
        );
    }
    block(-2.7, 4.8, -0.8, 0.91, 2.4, 0.97, "#694554");
    block(-2.7, 7.2, -0.8, 1.2, 0.45, 1.2, "#e1a36d");
    block(-1, 4.1, 3.14, 1, 1, 0.11, "#71382b");
    block(-1, 4.24, 3.21, 0.73, 0.7, 0.1, "#ffdf80");
    block(-1.5, 0, 2.7, 1.33, 2.55, 0.25, "#813e32");
    for (const x of [0.55, -3.02]) {
      block(x, 1.17, 2.7, 1.23, 1.51, 0.16, "#733932");
      block(x, 1.3, 2.8, 0.95, 1.18, 0.08, "#fff083");
      block(x, 1.2, 2.9, 0.13, 1.42, 0.05, "#ad5a36");
    }
    for (let z = 3; z <= 7; z++) block(-1.5 + Math.sin(z) * 0.4, 0, z, 2, 0.14, 0.9, "#edbf75");
    for (let i = -4; i <= 4; i++) block(i, -0.02, -0.9, 1, 0.14, 1, "#b6623c");
    for (let z = 3; z <= 6; z++) block(4, 0.06, z, 0.23, 1.3, 0.23, "#fff4d0");
    block(4, 0.82, 4.5, 0.3, 0.27, 3.4, "#ffda9d");
  } else {
    function tower(x: number, z: number, w: number, h: number, neon: string) {
      block(x, 0, z, w, h, w, "#28264f");
      block(x, h, z, w + 0.25, 0.37, w + 0.25, neon);
      block(x, h + 0.37, z, w * 0.87, 0.41, w * 0.87, "#7155af");
      block(x, h + 0.77, z, w * 0.6, 0.52, w * 0.6, "#45356f");
      if (h > 7) {
        block(x, h + 1, z, 0.13, 2, 0.13, "#d4bafd");
        block(x, h + 3, z, 0.29, 0.36, 0.29, "#ff87ce");
      }
      for (let row = 1; row < h - 0.6; row += 1.18)
        for (let col = -w / 2 + 0.51; col < w / 2 - 0.27; col += 0.86) {
          block(x + col, row, z + w / 2, 0.45, 0.59, 0.05, random() > 0.43 ? neon : "#574785");
          block(x - w / 2, row, z + col, 0.06, 0.6, 0.41, random() > 0.55 ? neon : "#443872");
        }
      block(x - w / 2, 0.5, z + w / 2, 0.15, h - 0.48, 0.16, "#916be8");
    }
    tower(0, -4, 3.5, 10.5, "#dd89ff");
    tower(4, -3, 3.5, 7.6, "#8dbdff");
    tower(-4, -3, 3.3, 7, "#a68cff");
    tower(-6, 1, 2.3, 4.8, "#fa7dc4");
    tower(6, 1.3, 2.6, 5, "#e7acff");
    tower(1, 0.2, 3.1, 5.4, "#7bf9f5");
    tower(4, 4, 2.5, 3.4, "#c28dff");
    for (let i = 0; i < 5; i++) block(-1.6, 0.08, 2 + i, 2.6, 0.12, 0.83, "#46336d");
    for (const x of [-5, 2]) {
      block(x, 0, 4, 0.22, 3, 0.22, "#312d60");
      block(x, 3, 4, 0.5, 0.77, 0.5, "#fbb0ff");
    }
  }
  // A tiny helmet, mirrored visor and boots in the colors of each profile.
  const botX = city ? -2.62 : 2.05,
    botZ = 4.1;
  const pixels = [
    "     oo    ",
    "    oo     ",
    "  aaaaaaa  ",
    " abbbbbbba ",
    "abdddddddba",
    "abdwwdwwdba",
    "abdddddddba",
    " aaaaaaaab ",
    "  bbbbbbb  ",
    " abbbdbbba ",
    " abaabaaa  ",
    "  dd   dd  ",
  ];
  const colors: Record<string, string> = {
    a: city ? "#9464f0" : "#60ad3b",
    b: accent,
    d: "#161938",
    w: "#fffbea",
    o: city ? "#ffd091" : "#c2ff69",
  };
  const robotStart = blocks.length;
  pixels.forEach((line, y) =>
    [...line].forEach((p, x) => {
      if (p !== " ")
        block(
          botX + (x - 5) * 0.34,
          (11 - y) * 0.34 + (city ? 0.2 : 0),
          botZ,
          0.34,
          0.34,
          y < 8 ? 1.56 : 1.08,
          colors[p],
        );
    }),
  );
  function batch(parts: typeof blocks) {
    const mesh = new T.InstancedMesh(cube, material, parts.length);
    parts.forEach(({ matrix, color }, i) => {
      mesh.setMatrixAt(i, matrix);
      mesh.setColorAt(i, color);
    });
    group.add(mesh);
    return mesh;
  }
  batch(blocks.slice(0, robotStart));
  const robot = batch(blocks.slice(robotStart));
  return { group, robot };
}
