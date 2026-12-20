import test from "node:test";
import assert from "node:assert/strict";
import { existsSync, readFileSync } from "node:fs";

for (const lang of ["en", "ko"]) {
  test("GitHub Pages links and demo controls: " + lang, () => {
    const html = readFileSync(lang === "en" ? "dist/index.html" : "dist/ko/index.html", "utf8");
    assert.ok(html.includes('<html lang="' + lang + '"'));
    for (const [, path] of html.matchAll(/(?:src|href)="(\/[^"]+)"/g)) {
      assert.ok(path.startsWith("/ghplus/"), path);
      assert.ok(
        existsSync("dist/" + path.slice(8) + (path.endsWith("/") ? "index.html" : "")),
        path,
      );
    }
    for (const id of ["demo", "features", "install", "switch", "guard", "who", "motion"])
      assert.ok(html.includes('id="' + id + '"'), id);
    assert.equal(
      (html.match(/data-copy="brew install justn-hyeok\/tap\/ghplus"/g) ?? []).length,
      2,
    );
  });
}
