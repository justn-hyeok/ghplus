# How much JSON does ghplus return?

Run `python3 scripts/benchmark.py` from the repository root with Go and Python 3 on macOS or Linux. It builds the CLI, generates the same synthetic PR and CI data for both modes, and replaces only the `gh` executable. No GitHub account is needed. To reproduce token counts too:

    python3 -m venv /tmp/ghplus-bench
    /tmp/ghplus-bench/bin/python -m pip install tiktoken==0.14.0
    /tmp/ghplus-bench/bin/python scripts/benchmark.py --tokens

The first token run downloads the `o200k_base` encoding if it is missing. The [fixture generator and assertions](../scripts/benchmark.py) record UTF-8 stdout including its final newline. Each pair below is **full → short**.

| View | Checks or jobs | Bytes | Tokens | gh processes |
|---|---:|---:|---:|---:|
| PR | 1 | 385 → 189 | 108 → 49 | 2 → 2 |
| PR | 10 | 943 → 189 | 261 → 49 | 2 → 2 |
| PR | 50 | 3463 → 189 | 941 → 49 | 2 → 2 |
| CI | 1 | 302 → 186 | 79 → 48 | 3 → 4 |
| CI | 10 | 1725 → 186 | 457 → 48 | 3 → 4 |
| CI | 50 | 8125 → 186 | 2137 → 48 | 3 → 4 |

- `ghp pr 42 --json` vs `ghp pr 42 --compact`. One review, one failing check. Compact keeps seven overview fields and drops change counts, reviews and individual checks. Selecting the same seven fields with native `gh pr view --json` can also produce a small result.
- `ghp ci 7 --json` vs `ghp ci 7 --summary`. Each job has one step. Exactly one job fails with `command not found`. Summary drops successful jobs and requests failed logs once to identify known diagnostics. More failures or longer names can increase the output.

Every command runs once per case. Process counts include the local credential lookup. They do not measure HTTP requests. Both modes use ghplus. These numbers describe fixture output, not end-to-end model cost, speed, or savings over a tuned gh command.
