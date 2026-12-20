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
    assert.equal(data["@id"], root + "#software");
    assert.equal(data.codeRepository, data.author.url + "/ghplus");
    assert.ok(html.includes('href="' + data.author.url + '"'));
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

test("Every guide is linked, localized and readable without JavaScript", () => {
  const urls = Array.from(
    readFileSync("dist/sitemap.xml", "utf8").matchAll(/<loc>(.*?)<\/loc>/g),
    (m) => m[1],
  );
  const index = readFileSync("dist/llms.txt", "utf8");
  const titles = new Set();
  assert.equal(new Set(urls).size, 12);
  for (const url of urls) {
    assert.ok(url.startsWith(root) && index.includes("(" + url + ")"), url);
    const path = url.slice(root.length);
    const ko = path.startsWith("ko/");
    const slug = path.replace(/^ko\//, "");
    const html = readFileSync("dist/" + path + "index.html", "utf8");
    const title = html.match(/<title>(.*?)<\/title>/)[1];
    assert.ok(!titles.has(title), title);
    titles.add(title);
    assert.equal(html.match(/<h1\b/g).length, 1);
    assert.doesNotMatch(html, /noindex/i);
    assert.ok(html.includes(`rel="canonical" href="${url}"`));
    assert.ok(html.includes(`property="og:url" content="${url}"`));
    for (const locale of ["en", "ko", "x-default"]) {
      const alt = root + (locale === "ko" ? "ko/" : "") + slug;
      assert.ok(urls.includes(alt) && html.includes(`hreflang="${locale}" href="${alt}"`));
    }
    if (!slug) continue;
    const home = readFileSync(ko ? "dist/ko/index.html" : "dist/index.html", "utf8");
    assert.ok(home.includes(`href="${new URL(url).pathname}"`), url);
    const article = JSON.parse(
      html.match(/<script type="application\/ld\+json">(.*?)<\/script>/s)[1],
    );
    assert.equal(article["@type"], "TechArticle");
    assert.equal(article.inLanguage, ko ? "ko" : "en");
    assert.equal(article.url, url);
    assert.equal(article.about["@id"], root + "#software");
    assert.equal(article.author.name, "justn-hyeok");
    assert.equal(article.citation.length, 3);
    for (const link of article.citation) assert.ok(html.includes('href="' + link + '"'), link);
    assert.ok(article.description.includes("ghplus"));
    if (slug === "read-only-github-mcp/") {
      const samples = [...html.matchAll(/<code[^>]*>({.*?})<\/code>/gs)].map((m) =>
        JSON.parse(m[1].replaceAll("&quot;", '"')),
      );
      assert.deepEqual(samples[0].mcpServers.ghplus.args, ["--profile", "work", "mcp"]);
      assert.equal(samples[1].name, "ghplus_ready");
    }
    assert.match(html, /<code[^>]*>ghp /);
  }
});
