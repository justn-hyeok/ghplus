"""Measure ghplus stdout and gh invocations on deterministic, offline fixtures."""

import argparse
import json
import subprocess
import sys
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]

# Only the gh subprocess is simulated. Reject any unexpected command.
FAKE_GH = """#!/usr/bin/env python3
import json
from pathlib import Path
import sys

args = sys.argv[1:]
with open("calls", "a") as calls:
    print(args[0], file=calls)
if args[:2] == ["auth", "token"]:
    print("fixture")
elif args[:3] == ["pr", "view", "42"]:
    pr = json.loads(Path("pr.json").read_text())
    print(json.dumps({k: pr[k] for k in args[4].split(",")}, separators=(",", ":")))
elif args[:4] == ["run", "view", "7", "--json"]:
    print(Path("run.json").read_text())
elif args[:2] == ["api", "repos/{owner}/{repo}/actions/runs/7/jobs?per_page=100"]:
    print(Path("jobs.json").read_text())
elif args == ["run", "view", "7", "--log-failed"]:
    print("test: command not found")
else:
    sys.exit("unexpected gh command")
"""


def fixture(path, count):
    checks, jobs = [], []
    for i in range(count):
        result = "failure" if i == 0 else "success"
        name = f"test-{i}"
        checks.append(dict(name=name, status="COMPLETED", conclusion=result.upper()))
        jobs.append(
            dict(
                databaseId=i + 1,
                name=name,
                status="completed",
                conclusion=result,
                steps=[
                    dict(name="test", number=1, status="completed", conclusion=result)
                ],
            )
        )
    pr = dict(
        number=42,
        title="Update checkout logic",
        url="https://github.com/example/app/pull/42",
        state="OPEN",
        additions=18,
        deletions=7,
        changedFiles=3,
        mergeable="MERGEABLE",
        mergeStateStatus="BLOCKED",
        reviewDecision="APPROVED",
        statusCheckRollup=checks,
        latestReviews=[dict(author=dict(login="alice"), state="APPROVED")],
    )
    run = dict(
        databaseId=7,
        workflowName="CI",
        conclusion="failure",
        status="completed",
        url="https://github.com/example/app/actions/runs/7",
    )
    for key, data in (("pr", pr), ("run", run), ("jobs", jobs)):
        (path / (key + ".json")).write_text(json.dumps(data, separators=(",", ":")))


def measure(path, args, encoding):
    calls = path / "calls"
    calls.write_text("")
    env = dict(PATH=str(path), HOME=str(path), XDG_CONFIG_HOME=str(path))
    data = subprocess.check_output(
        [path / "ghp", "--profile", "demo", *args], cwd=path, env=env
    )
    tokens = len(encoding.encode(data.decode())) if encoding else None
    return json.loads(data), len(data), tokens, len(calls.read_text().splitlines())


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--tokens",
        action="store_true",
        help="also count o200k_base tokens with tiktoken",
    )
    options = parser.parse_args()
    encoding = None
    if options.tokens:
        import tiktoken

        encoding = tiktoken.get_encoding("o200k_base")
    with tempfile.TemporaryDirectory() as tmp:
        path = Path(tmp)
        subprocess.run(
            ["go", "build", "-o", path / "ghp", "./cmd/ghplus"], cwd=ROOT, check=True
        )
        (path / "python3").symlink_to(sys.executable)
        (path / "gh").write_text(FAKE_GH)
        (path / "gh").chmod(0o700)
        profiles = path / "ghplus/profiles"
        profiles.mkdir(parents=True)
        (profiles / "demo").write_text("v1\talice\n")
        print("view count bytes(full/short) tokens(full/short) gh_calls(full/short)")
        for count in (1, 10, 50):
            fixture(path, count)
            for view, number, flag in (
                ("pr", "42", "--compact"),
                ("ci", "7", "--summary"),
            ):
                full, size, tokens, calls = measure(
                    path, [view, number, "--json"], encoding
                )
                short, reduced, compact_tokens, compact_calls = measure(
                    path, [view, number, flag], encoding
                )
                assert reduced < size
                assert (calls, compact_calls) == ((2, 2) if view == "pr" else (3, 4))
                if encoding:
                    row = f"| {view.upper()} | {count} | {size} → {reduced} | {tokens} → {compact_tokens} | {calls} → {compact_calls} |"
                    assert row in (ROOT / "docs/benchmarks.md").read_text(), row
                if view == "pr":
                    assert len(full["statusCheckRollup"]) == count
                    assert short == {
                        k: full[k]
                        for k in (
                            "number",
                            "title",
                            "url",
                            "state",
                            "reviewDecision",
                            "mergeable",
                            "mergeStateStatus",
                        )
                    }
                else:
                    assert len(full["jobs"]) == count
                    assert short["conclusion"] == full["conclusion"] == "failure"
                    assert short["failedJobs"] == [
                        {"name": "test-0", "steps": ["test"], "conclusion": "failure"}
                    ]
                    assert short["errors"] == ["command not found"]
                print(
                    view,
                    count,
                    f"{size}/{reduced}",
                    f"{tokens}/{compact_tokens}" if encoding else "-",
                    f"{calls}/{compact_calls}",
                )


if __name__ == "__main__":
    main()
