import { pages, repo } from "../guides";
import type { APIRoute } from "astro";
export const GET: APIRoute = ({ site }) =>
  new Response(
    `# ghplus

> ghplus (ghp) is a GitHub CLI wrapper for per-checkout accounts, pull request checks and GitHub Actions logs. Authentication stays with gh. Git author and push credentials are separate.

## Guides

${pages(site!)
  .map(({ title, url }) => `- [${title}](${url})`)
  .join("\n")}

## Reference

- [CLI manual](${repo}/blob/main/docs/en/guide.md)
- [한국어 사용법](${repo}/blob/main/docs/ko/guide.md)
- [Agent setup](${repo}/blob/main/AGENTS.md)
- [Source and license](${repo})
`,
    { headers: { "Content-Type": "text/plain; charset=utf-8" } },
  );
