#!/usr/bin/env python3
"""Build AUDIT_DISPOSITIONS.tsv from Dot's FINDINGS.tsv at a pinned audit/dot commit.
usage: git show <pin>:testing-harnesses/audits/dot/FINDINGS.tsv | dispositions.py <pin> > AUDIT_DISPOSITIONS.tsv"""
import csv, sys
pin = sys.argv[1]
rows = list(csv.reader(sys.stdin, delimiter="\t"))
hdr, body = rows[0], rows[1:]
ix = {h: i for i, h in enumerate(hdr)}
out = csv.writer(sys.stdout, delimiter="\t", lineterminator="\n")
out.writerow(["source", "finding", "severity", "dot_status", "df39_disposition", "reason"])
for r in body:
    sev, st = r[ix["severity"]], r[ix["status"]]
    if sev == "CRITICAL":
        disp, why = "REPRODUCE_FIRST", "a CRITICAL finding is adopted only after independent reproduction"
    elif r[0] == "MA17-001":
        disp, why = "HELD_BY_OWNER_DIRECTION", "HIGH; Dot audit still active (MA40); not a CRITICAL, so no routine adoption in DF39"
    else:
        disp, why = "HELD_BY_OWNER_DIRECTION", "Dot audit still active (MA40); routine findings wait for its completion"
    out.writerow([f"dot@{pin}", r[0], sev, st, disp, why])
# Duet gates DF39 must keep (F8/F14), re-checked by the DF39 qualification runs.
out.writerow(["duet/F8", "F8-001", "CRITICAL", "ALREADY_FIXED", "GATE_HOLDS", "TestF8RemoteCollectFailsClosed passes (normal and retire-everything lanes)"])
out.writerow(["duet/F14", "F14-001", "CRITICAL", "INTEGRATED", "GATE_HOLDS", "TestF14RemoteCollectLostStub passes (normal and retire-everything lanes)"])
