#!/usr/bin/env python3
"""Compact receipts: one line per t1run-v6 evidence file that a README number rests on.

usage: receipts.py LABEL=PATH... > raw/receipts.tsv
Each line binds the label to the evidence file's sha256 and to the run's own identity fields, so a reader can
check that a committed summary came from a run of the pinned source with the stated selection and statuses.
"""
import hashlib, json, sys

COLS = ["label", "schema", "evidence_sha256", "run_id", "mode", "scope", "strict", "source_hash", "test_binary_sha256",
        "identity", "selection_digest", "selected", "fresh", "reused", "statuses", "exit", "wall_s", "test_cpu_s"]

def main(args):
    print("# " + "\t".join(COLS))
    for a in args:
        label, path = a.split("=", 1)
        raw = open(path, "rb").read()
        d = json.loads(raw)
        if d.get("schema") not in ("t1run-v5", "t1run-v6"):
            sys.exit(f"{path}: not t1run evidence")
        st = ",".join(f"{k}:{v}" for k, v in sorted(d.get("statuses", {}).items()))
        row = [label, d["schema"], hashlib.sha256(raw).hexdigest(), d["run_id"], d["mode"], d.get("selection_scope", ""),
               str(d.get("strict")).lower(), d["source_hash"][:16], d["test_binary_sha256"][:16], d["identity"],
               d.get("selection_digest", "")[:16], str(d["selected"]), str(d["fresh"]), str(d["reused"]), st,
               str(d["exit"]), "%.1f" % d["wall_seconds"], "%.1f" % d["test_cpu_seconds"]]
        print("\t".join(row))

if __name__ == "__main__":
    main(sys.argv[1:])
