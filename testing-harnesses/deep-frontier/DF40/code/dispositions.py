#!/usr/bin/env python3
"""Build AUDIT_DISPOSITIONS.tsv from Dot's FINDINGS.tsv at a pinned audit/dot commit.
usage: git show <pin>:testing-harnesses/audits/dot/FINDINGS.tsv | dispositions.py <pin> > AUDIT_DISPOSITIONS.tsv"""
import csv, sys
pin = sys.argv[1]
# Findings whose code DF40 touched; held, not adopted (no CRITICAL among them).
OVERLAP = {
    "MA11-001": "DF40 B3 removes sealed-prefix hash work by reusing descriptor block hashes (segment files still hashed)",
    "LR16-005": "B3 trusts descriptor block hashes only after every segment file's SHA-256 verifies at open; checkpoint proof unchanged",
    "LR27-002": "DF40 separates compact payloads from J2 framing with its own journalcompact feature",
    "MA26-003": "inspectJournal now reads through journalLog and reports sealed history",
    "MA26-006": "inspectJournal now reads through journalLog and reports sealed history",
    "MA26-007": "inspectJournal's SHA-256 is now of the logical stream",
    "MA26-009": "inspectJournal now reads through journalLog and reports sealed history",
}
rows = list(csv.reader(sys.stdin, delimiter="\t"))
hdr, body = rows[0], rows[1:]
ix = {h: i for i, h in enumerate(hdr)}
out = csv.writer(sys.stdout, delimiter="\t", lineterminator="\n")
out.writerow(["source", "finding", "severity", "dot_status", "df40_disposition", "reason"])
for r in body:
    sev, st = r[ix["severity"]], r[ix["status"]]
    if sev == "CRITICAL":
        disp, why = "REPRODUCE_FIRST", "a CRITICAL finding is adopted only after independent reproduction"
    elif r[0] == "MA17-001":
        disp, why = "HELD_BY_OWNER_DIRECTION", "HIGH; Dot audit still active (MA48); not a CRITICAL, so no routine adoption in DF40"
    elif r[0] in OVERLAP:
        disp, why = "HELD_BY_OWNER_DIRECTION", "Dot audit still active (MA48); overlaps DF40: " + OVERLAP[r[0]]
    else:
        disp, why = "HELD_BY_OWNER_DIRECTION", "Dot audit still active (MA48); routine findings wait for its completion"
    out.writerow([f"dot@{pin}", r[0], sev, st, disp, why])
# Duet gates DF40 must keep (F8/F14), re-checked by the DF40 qualification runs.
out.writerow(["duet/F8", "F8-001", "CRITICAL", "ALREADY_FIXED", "GATE_HOLDS", "TestF8RemoteCollectFailsClosed passes (normal and retire-everything lanes)"])
out.writerow(["duet/F14", "F14-001", "CRITICAL", "INTEGRATED", "GATE_HOLDS", "TestF14RemoteCollectLostStub passes (normal and retire-everything lanes)"])
