import * as T from "three";
import source from "./mark.svg?raw";

// Sample the same pixel grid as the static logo, keeping one cube per filled cell.
export function markCells() {
  const svg = new DOMParser().parseFromString(source, "image/svg+xml");
  const ctx = document.createElement("canvas").getContext("2d")!;
  const cells: { x: number; y: number; green: boolean }[] = [];
  svg.querySelectorAll("path").forEach((node, i) => {
    const path = new Path2D(node.getAttribute("d")!);
    for (let y = 0; y < 23; y++)
      for (let x = 0; x < 41; x++) {
        if (ctx.isPointInPath(path, x + 0.5, y + 0.5, "evenodd"))
          cells.push({ x: x - 20, y: 11 - y, green: i === 1 });
      }
  });
  return cells;
}
export function makeMark() {
  const cells = markCells();
  const geometry = new T.BoxGeometry(1.003, 1.003, 5.6);
  const colors = new Float32Array(geometry.attributes.position.count * 3);
  const normal = geometry.attributes.normal;
  for (let i = 0; i < normal.count; i++) {
    const light = normal.getZ(i) > 0.5 ? "#ffffff" : normal.getY(i) < 0 ? "#7865bd" : "#ae9bdc";
    new T.Color(light).toArray(colors, 3 * i);
  }
  geometry.setAttribute("color", new T.BufferAttribute(colors, 3));
  const mesh = new T.InstancedMesh(
    geometry,
    new T.MeshBasicMaterial({ vertexColors: true, transparent: true }),
    cells.length,
  );
  mesh.frustumCulled = false;
  cells.forEach((c, i) => mesh.setColorAt(i, new T.Color(c.green ? "#bdff72" : "#fffcef")));
  function arrange(p: number) {
    cells.forEach(({ x, y }, i) => {
      const spread = p * p;
      mesh.setMatrixAt(
        i,
        new T.Matrix4().makeTranslation(
          x + spread * 55 * Math.sin(i * 17),
          y + spread * 39 * Math.cos(i * 7),
          spread * 19 * Math.sin(i),
        ),
      );
    });
    mesh.instanceMatrix.needsUpdate = true;
  }
  return { mesh, arrange, cells };
}
