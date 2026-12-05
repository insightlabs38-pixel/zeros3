import csv
import hashlib
import subprocess
import sys
from pathlib import Path

out, repo, parent = sys.argv[1:]
out = Path(out)
prefix = "testing-harnesses/audits/dot/"
pin = "a87a40f288f58495b4ec8049522ff31cd2fb4d43"

def old(f):
    return subprocess.check_output(
        ["git", "-C", repo, "show", parent + ":" + prefix + f]
    ).rstrip(b"\n") + b"\n"

def add(f, rows):
    (out / f).write_bytes(old(f) + "".join(
        "\t".join(map(str, x)) + "\n" for x in rows
    ).encode())

with (out / "MA56/raw/admissions.tsv").open() as f:
    rows = list(csv.DictReader(f, delimiter="\t"))
add("FINDINGS.tsv", [
    (f'MA56-{v["id"]}', pin, v["symbols"], v["mechanism"], v["severity"],
     v["class"], v["contract"], v["effect"], v["scope"], f'MA56/raw/{v["evidence"]}',
     v["confidence"], v["status"], v["next"])
    for v in rows
])
add("PATCH_INDEX.tsv", [
    (f'MA56-{v["id"]}', pin, path := f'MA56/patches/{v["patch"]}.patch',
     hashlib.sha256((out/path).read_bytes()).hexdigest(), v["symbols"],
     "MA56/REPRODUCE.md", v["status"], v["next"])
    for v in rows if v["patch"]
])
add("COVERAGE.tsv", [
    ("MA56", pin, "zeros3.go", 88660, 89562,
     "authSoftLimit .. rgEval.closureKey", (out/"MA56/raw/scope.sha256").read_text().split()[0],
     "REVIEWED", f'MA56-{rows[0]["id"]}..{rows[-1]["id"]}', pin)
])
(out/"IDEAS.md").write_bytes(old("IDEAS.md") + b"""
### MA56-IDEA-01: Exact persistent cache generation cost is distinct from authority storage
An R entry is disposable and valid only under the existing model/executable identity. Re-evaluate any proposed selective retention on native churn, plus run-wide time/bytes and exact modeled output, not just same-cache loads. Keep legacy read semantics unless a new format has enough benefit and a deliberate invalidation rule.

### MA56-IDEA-02: Measure selection memo entropy and actual distinct closures
The in-pass memo encodes the ordered selected nodes before a lookup. A fingerprint alone cannot be plan authority. Instrument exact closure reuse, shared dependencies, read-model economics and connected optimizer time before proposing another map or hash. Oversized closures must still bypass exact memoization.
""")
