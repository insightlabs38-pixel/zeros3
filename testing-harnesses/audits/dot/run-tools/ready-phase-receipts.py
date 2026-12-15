"""Print only completed normal/race receipt pairs for named unfinished stages."""
from pathlib import Path
import argparse
import hashlib
import re

args = argparse.ArgumentParser(description=__doc__)
args.add_argument("stages", nargs="+")
opts = args.parse_args()
for stage in sorted(set(opts.stages)):
    if not re.fullmatch(r"(?:ma|lr)[0-9]+", stage):
        args.error(f"not a registered audit stage: {stage}")
    base = Path(stage)
    if base.is_symlink() or (base / "raw").is_symlink():
        args.error(f"not a regular stage directory: {stage}")
    complete = base / "run.exit"
    if complete.is_file() and complete.read_text().strip() == "0":
        continue
    for name in ("focus", "race"):
        log = base / "raw" / (name + ".log")
        marker = log.with_suffix(log.suffix + "." + name + ".sha256")
        if any(f.is_symlink() for f in (log, marker)):
            args.error(f"symlink receipt not supported: {stage}/{name}")
        if not log.is_file() or not marker.is_file():
            continue
        m = re.fullmatch(r"([0-9a-f]{64}) ([0-9a-f]{64})\n", marker.read_text())
        if not m:
            continue
        with log.open("rb") as f:
            content_sha = hashlib.file_digest(f, "sha256").hexdigest()
            f.seek(0)
            missing_tests = any(line.rstrip(b"\r\n") == b"testing: warning: no tests to run" for line in f)
        if content_sha == m[2] and not missing_tests:
            print(log)
            print(marker)
