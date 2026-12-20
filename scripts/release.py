"""Preview a stable release or open its PR using the maintainer's ghp profile."""
import argparse
import json
import re
import subprocess
from pathlib import Path

REPO = "justn-hyeok/ghplus"
SCHEMA = Path("internal/agent/schema.go")
CHANGELOG = Path("CHANGELOG.md")


def output(*args, data=None):
    return subprocess.check_output(args, input=data, text=True).strip()


def git(*args):
    return output("git", *args)


def ghp(*args, data=None):
    return output("ghp", "--expect-login", REPO.split("/")[0], "--", *args, data=data)


def api(path, **body):
    command = ["api", f"repos/{REPO}/{path}"]
    if body:
        command.extend(["--input", "-"])
    return json.loads(ghp(*command, data=json.dumps(body) if body else None))


def next_version(current, bump, history):
    if bump == "auto":
        if re.search(r"^(?:[a-z]+(?:\([^)]+\))?!: |BREAKING[ -]CHANGE: )", history, re.M):
            bump = "major"
        elif re.search(r"^feat(?:\([^)]+\))?: ", history, re.M):
            bump = "minor"
        else:
            bump = "patch"
    parts = list(map(int, current.split(".")))
    index = ["major", "minor", "patch"].index(bump)
    parts[index] += 1
    return ".".join(map(str, parts[:index + 1] + [0] * (2 - index)))


def prepare(bump):
    source = SCHEMA.read_text()
    current, = re.findall(r'^const Version = "(\d+\.\d+\.\d+)"$', source, re.M)
    previous = "v" + current
    git("merge-base", "--is-ancestor", previous, "HEAD")
    commits = previous + "..HEAD"
    history = git("log", "--format=%B", commits)
    if not history:
        raise SystemExit("No changes since " + previous)
    version = next_version(current, bump, history)
    tag = "v" + version
    changes = git("log", "--no-merges", "--format=- %s (%h)", commits)
    notes = f"## [{tag}](https://github.com/{REPO}/compare/{previous}...{tag})\n\n{changes}\n"
    files = {SCHEMA: source.replace(f'const Version = "{current}"', f'const Version = "{version}"')}
    for lang in ("en", "ko"):
        guide = Path("docs", lang, "guide.md")
        text = guide.read_text()
        old = f"ghplus_{current}_"
        if text.count(old) != 3:
            raise SystemExit(f"Check the download examples in {guide}")
        files[guide] = text.replace(old, f"ghplus_{version}_")
    title = "# Changelog\n\n"
    prior = CHANGELOG.read_text() if CHANGELOG.exists() else title
    if not prior.startswith(title) or f"## [{tag}]" in prior:
        raise SystemExit("Check the changelog before releasing")
    files[CHANGELOG] = title + notes + "\n" + prior[len(title):]
    return previous, tag, files, notes


def open_pr(previous, tag, files, notes):
    base = git("rev-parse", "HEAD")
    if git("status", "--porcelain") or git("branch", "--show-current") != "main":
        raise SystemExit("Start from a clean main checkout")
    if api("commits/main")["sha"] != base or api("releases/latest")["tag_name"] != previous:
        raise SystemExit("Check main and the latest release")
    branch = "release/" + tag
    for ref in ("heads/" + branch, "tags/" + tag):
        if any(item["ref"] == "refs/" + ref for item in api("git/matching-refs/" + ref)):
            raise SystemExit("Already exists: " + ref)
    # Create only new objects and a new ref. Never update an existing branch.
    entries = [{"path": str(path), "mode": "100644", "type": "blob", "content": content}
               for path, content in files.items()]
    tree = api("git/trees", base_tree=git("rev-parse", "HEAD^{tree}"), tree=entries)
    title = f"chore: release {tag}"
    commit = api("git/commits", message=title, tree=tree["sha"], parents=[base])
    api("git/refs", ref="refs/heads/" + branch, sha=commit["sha"])
    print(ghp("pr", "create", "--repo", REPO, "--base", "main", "--head", branch,
              "--title", title, "--body", "Merging this PR publishes the release after CI passes.\n\n" + notes))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("bump", choices=["auto", "major", "minor", "patch"], default="auto", nargs="?")
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--stage", action="store_true", help="write preview files in a disposable checkout")
    mode.add_argument("--pr", action="store_true", help="create the branch and release PR")
    args = parser.parse_args()
    plan = prepare(args.bump)
    if args.pr:
        open_pr(*plan)
    else:
        if args.stage:
            if git("status", "--porcelain"):
                raise SystemExit("Stage only in a clean checkout")
            for path, text in plan[2].items():
                path.write_text(text)
        print(plan[3])
