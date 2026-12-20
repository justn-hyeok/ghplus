import { pages } from "../guides";
import type { APIRoute } from "astro";
export const GET: APIRoute = ({ site }) => {
  const entries = pages(site!).map(({ url }) => `  <url><loc>${url}</loc></url>`);
  return new Response(
    `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
${entries.join("\n")}
</urlset>
`,
    { headers: { "Content-Type": "application/xml" } },
  );
};
