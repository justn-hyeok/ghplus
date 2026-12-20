# ghplus website

Run `npm ci` and `npm run dev` with Node.js 24. Open the printed URL under `/ghplus/` or `/ghplus/ko/`. For a production check, run `npm run build && node --test test.mjs`.

The demo runs entirely in the browser using fictional accounts. Test both languages, switching checkouts, the login guard and the copy button. Check a narrow screen and reduced motion. The static island images also serve browsers without WebGL.

The Website workflow deploys this directory to GitHub Pages on changes to main. It does not publish CLI releases.
