# Changelog

## [v0.4.0](https://github.com/justn-hyeok/ghplus/compare/v0.3.1...v0.4.0)

### Choose a GitHub account by origin

Register a default for an owner with `ghp profile route acme work`. Use `ghp profile route acme/sandbox personal` for a repository exception. Both profiles must already exist. Inspect defaults with `ghp profile routes` and remove one with `ghp profile unroute acme/sandbox`.

Explicit `--profile` and checkout bindings still win. Rules are opt-in and pin the login. A changed login stops the command. Unbinding a checkout exposes matching defaults. Git author, SSH keys and push credentials stay separate.

### Measure agent output

[Reproduce the PR and CI benchmarks](https://github.com/justn-hyeok/ghplus/blob/v0.4.0/docs/benchmarks.md) with synthetic data. With 10 checks or jobs and one failure, PR compact output used 49 instead of 261 tokens and CI summary used 48 instead of 457 (o200k_base). CI summary makes one extra gh call for failed logs.

Explore the [interactive demo and bilingual guides](https://justn-hyeok.github.io/ghplus/).

## [v0.3.1](https://github.com/justn-hyeok/ghplus/compare/v0.3.0...v0.3.1)

- Automate stable release PRs, preview builds and signed provenance (23ce7a5)
- Isolate gh query credentials and filter CI jobs without rebuilding run JSON (583a932)
- Share ordered profile diagnostics with up to four concurrent checks (5bd11a4)
- Reuse checkout discovery and overlap verified status queries (addec09)
- Record compatibility, coverage and archive checks (b7f3c80)
- Move the Go entry point, guides and packaging together (97d47dc)
- Keep PR readiness and workflow inspection in their own packages (af1a5e4)
- Separate login verification and GitHub query errors from CLI dispatch (3307164)
- Record the target repository layout and migration checks (741a714)
- Give gh+ a pixel identity and show account switching in the first screen (234f3c5)
- Introduce the gh+ mark, bilingual README and two-checkout terminal demo (b3e6235)

## [v0.3.0](https://github.com/justn-hyeok/ghplus/releases/tag/v0.3.0)

- Added agent workflows, account checks, PR readiness and CI waiting.
