import { runInNewContext } from "node:vm";
import test from "node:test";
import assert from "node:assert/strict";
import { existsSync, readFileSync } from "node:fs";

const root = "https://justn-hyeok.github.io/ghplus/";
for (const lang of ["en", "ko"]) {
  test("GitHub Pages links and demo controls: " + lang, () => {
    const html = readFileSync(lang === "en" ? "dist/index.html" : "dist/ko/index.html", "utf8");
    assert.ok(html.includes('<html lang="' + lang + '"'));
    const url = root + (lang === "ko" ? "ko/" : "");
    assert.ok(html.includes(`<link rel="canonical" href="${url}"`));
    for (const locale of ["en", "ko", "x-default"])
      assert.ok(
        html.includes(`hreflang="${locale}" href="${root}${locale === "ko" ? "ko/" : ""}"`),
      );
    assert.ok(readFileSync("dist/sitemap.xml", "utf8").includes(`<loc>${url}</loc>`));
    const data = JSON.parse(html.match(/<script type="application\/ld\+json">(.*?)<\/script>/s)[1]);
    assert.equal(data.url, url);
    assert.equal(data.name, "ghplus");
    assert.equal(html.match(/<details /g).length, 3);
    for (const [, href] of html.matchAll(/(?:src|href)="(\/[^"]+)"/g)) {
      const path = new URL(href, root).pathname;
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

test("Language selection respects links, preference and browser order", () => {
  const html = readFileSync("dist/index.html", "utf8");
  const script = html.match(/<script>(.*?)<\/script>/s)[1];
  function redirect(languages, saved, lang = "en") {
    let target;
    runInNewContext(script, {
      URL,
      document: { documentElement: { lang } },
      navigator: { languages, language: languages[0] },
      localStorage: { getItem: () => saved },
      location: { href: root + "?ref=test#demo", replace: (url) => (target = url.href) },
    });
    return target;
  }
  assert.equal(redirect(["fr", "ko-KR", "en"]), root + "ko/?ref=test#demo");
  assert.equal(redirect(["en-US", "ko"]), undefined);
  assert.equal(redirect(["ko"], "en"), undefined);
  assert.equal(redirect(["en"], "ko"), root + "ko/?ref=test#demo");
  assert.equal(redirect(["en"], "en", "ko"), undefined);
});
