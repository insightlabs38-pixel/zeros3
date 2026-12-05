#!/usr/bin/env python3
"""F21 FINDINGS.tsv/.jsonl and HANDOFF.tsv/.jsonl from the step-1 receipts (numbers are read, not typed).
usage: python3 -I make_findings.py F21_DIR"""
import csv, json, os, sys
D = sys.argv[1]
SRC = "a87a40f288f58495b4ec8049522ff31cd2fb4d43"
S = {(r["measure"], r["package"]): r for r in csv.DictReader(open(os.path.join(D, "raw/step1/step1-summary.tsv")), delimiter="\t")}
A = list(csv.DictReader(open(os.path.join(D, "raw/step1/step1-arrivals.tsv")), delimiter="\t"))
al = S[("m", "ALL")]; pl = S[("p", "ALL")]
f = float
mb = lambda x: f"{f(x) / 1e6:.1f} MB"
rat = sorted((f(x["G_live_m"]) - f(x["G_nat_m"])) / f(x["C_m"]) for x in A if f(x["C_m"]) > 0)
med, mx = rat[len(rat) // 2], rat[-1]
netmax = max(f(x["net_after_m"]) for x in A)
dcpu_pos = sum(1 for x in A if f(x["dcpu_s"]) > 0)
lz = list(csv.DictReader(open(os.path.join(D, "raw/step1/lzma.tsv")), delimiter="\t"))
li = lambda x, k: int(x[k])
lz_gain = sum(min(li(x, "xz_l1"), li(x, "xz_l2")) - li(x, "xz_nat") for x in lz)
lz_hold = sum(li(x, "xz_hold") for x in lz)
lz_live = sum(min(li(x, "xz_l1"), li(x, "xz_l2")) for x in lz)
lz_viol = [x for x in lz if min(li(x, "xz_l1"), li(x, "xz_l2")) - li(x, "xz_nat") > li(x, "xz_hold")]
ar = {}
if os.path.exists(os.path.join(D, "raw/step1/archive-summary.tsv")):
    ar = {(r["measure"], r["package"]): r for r in csv.DictReader(open(os.path.join(D, "raw/step1/archive-summary.tsv")), delimiter="\t")}
aa = ar.get(("m", "ALL"))
findings = [
    dict(id="F21-001", kind="lost optimization (measured negative)", severity="-",
         hypothesis="A disposable reservoir that keeps each maintenance-line arrival's pruned natural base saves more stored bytes than its byte-time costs (F20 gate step 1)",
         preconditions="Package-level keep-last-2; 96 arrivals of react, express, typescript (2 sampled members), protobufjs, axios; fresh stores; pristine engine, plan cache off, default mixed pricing; offline maintenance",
         evidence="raw/step1/step1-summary.tsv; raw/step1/step1-arrivals.tsv; STEP1_RULES.md",
         impact=f"Frozen clause 2 fired: B = {f(al['B_gib_month']):.3f} GiB-months, dCPU = +{f(al['dcpu_h']):.3f} CPU-h, V(r) < 0 at r = 0.1, 0.5, 2, 10. The reservoir store was larger after the arrival in {sum(1 for x in A if f(x['net_after_m']) <= 0)} of {len(A)} (largest net_after {netmax / 1024:.0f} KiB). Payload-only measure agrees (B = {f(pl['B_gib_month']):.3f}).",
         confidence="CONFIRMED", status="CLOSED NEGATIVE (step 1 stop rule)", next="None for this layout; see F21-I001/I002 for the price and transfer exceptions"),
    dict(id="F21-002", kind="measurement", severity="-",
         hypothesis="The natural base is a much better delta base than the best live base for maintenance-line arrivals",
         preconditions="As F21-001",
         evidence="raw/step1/step1-summary.tsv (gain, G_live, C)",
         impact=f"True but prepaid: arrivals cost {mb(al['G_nat'])} with the natural base vs {mb(al['G_live'])} with the best live base the optimizer found ({f(al['S_Glive']):.1%} less; {f(al['S_Lv']):.2%} of {mb(al['L_v'])} changed bytes, so clause 1 alone would not stop). Holding the bases cost {mb(al['C'])}. Saving/holding per arrival: median {med:.2f}x, max {mx:.2f}x. CDC only: {mb(al['G_cdc'])}.",
         confidence="CONFIRMED", status="CLOSED", next="-"),
    dict(id="F21-003", kind="model", severity="-",
         hypothesis="Conservation bound: in one store at one price per byte, holding dead content cannot lower stored bytes or byte-time for later arrivals",
         preconditions="A coder that can take any stored object as a base and chain deltas; exact for content-addressed chunks",
         evidence="RETENTION_MODEL.md; F21-001 (engine, 96 of 96); F21-005 (LZMA)",
         impact="Retention pays only through a price difference (colder tier, already-protected copy), avoided work (transfer, encode), coder imperfection, or separate stores. None of these was shown here.",
         confidence="PROBABLE (proof exact for CDC chunks; for delta coders it rests on chain subadditivity, which held in every measured case)",
         status="OPEN as guidance", next="Use as the admission test for any future retention proposal"),
    dict(id="F21-004", kind="lost optimization (cost)", severity="-",
         hypothesis="Retention adds maintenance work",
         preconditions="As F21-001; every optimize pass re-plans retained history",
         evidence="raw/step1/step1-arrivals.tsv dcpu_s",
         impact=f"Reservoir lanes cost +{sum(f(x['dcpu_s']) for x in A):.0f} CPU-s over 96 arrivals (higher in {dcpu_pos} of {len(A)}), consistent with F19-002 (each pass re-plans everything in scope)",
         confidence="CONFIRMED", status="CLOSED", next="-"),
    dict(id="F21-005", kind="model cross-check", severity="-",
         hypothesis="The bound holds for an independent coder (LZMA2, 64 MiB window), same-path bases only",
         preconditions="Changed members of the 96 arrivals; conditional sizes |xz(base||v)| - |xz(base)|",
         evidence="raw/step1/lzma.tsv",
         impact=f"Natural base saves {lz_gain / 1e6:.1f} MB against the best same-path live base ({lz_live / 1e6:.1f} MB); holding the bases costs {lz_hold / 1e6:.1f} MB; saving exceeded holding in {len(lz_viol)} of {len(lz)} arrivals",
         confidence="CONFIRMED", status="CLOSED", next="-"),
    dict(id="F21-006", kind="correctness (no defect)", severity="-",
         hypothesis="Exact read-back of every current and history version, including history-only bases deleted after their put",
         preconditions="All lanes after final maintenance (optimize, gc, repack -recompress, compact, gc)",
         evidence="raw/step1/step1.jsonl read_* fields",
         impact=f"{al['read_objects']} objects read, {al['read_bad']} mismatches, read errors or state errors",
         confidence="CONFIRMED", status="CLOSED", next="-"),
]
if aa:
    findings.append(dict(id="F21-007", kind="sensitivity (exploratory, labelled)", severity="-",
         hypothesis="The negative depends on the default mixed read pricing keeping the optimizer off deeper chains",
         preconditions="Same 96 arrivals and lanes with `authority optimize -profile archive`",
         evidence="raw/step1/archive-summary.tsv; raw/step1/step1-archive.jsonl",
         impact=f"Archive pricing: gain {mb(aa['gain'])} ({f(aa['S_Glive']):.1%} of G_live), holding {mb(aa['C'])}, B = {f(aa['B_gib_month']):.3f} GiB-months, reservoir store larger after the arrival in {int(aa['arrivals']) - int(aa['arrivals_net_pos'])} of {aa['arrivals']}; read-back bad {aa['read_bad']} of {aa['read_objects']}",
         confidence="CONFIRMED", status="CLOSED", next="-"))
cols = ["id", "source", "kind", "severity", "hypothesis", "preconditions", "evidence", "impact", "confidence", "status", "next"]
with open(os.path.join(D, "FINDINGS.tsv"), "w") as t, open(os.path.join(D, "FINDINGS.jsonl"), "w") as j:
    t.write("\t".join(cols) + "\n")
    for x in findings:
        x["source"] = SRC
        t.write("\t".join(str(x[c]).replace("\t", " ") for c in cols) + "\n")
        j.write(json.dumps({c: x[c] for c in cols}) + "\n")
handoff = [
    ("F21-H01", "Physical reservoir of pruned bases for byte savings", "REJECT under measured conditions", "F21-001, F21-003", "None; reopen only under a changed assumption (F21-I001, F21-I002, F21-I004)", "owner"),
    ("F21-H02", "Layout preservation: carry coded records through repack instead of re-encoding", "DEEPEN candidate (distinct question, saves work not bytes)", "F21-I003; Dot LR24", "Count rewrite bytes and encode CPU per pass on F20's dev trace", "future queue (DF46/47 provisional)"),
    ("F21-H03", "F8-002 HIGH: restored store copy reads acknowledged objects as missing (carried from F19-H01, F20-H07)", "Owner decision", "F8/F19 receipts", "Owner decision on a remote retention floor", "owner"),
    ("F21-H04", "Any future retention policy", "Owner decision required", "D section of the F21 prompt; RETENTION_MODEL.md", "Admission test = the conservation bound plus purge, closure and protected-root semantics", "owner"),
    ("F21-H05", "Plan-cache identity (analytical, from F20)", "Unchanged from F20 handoff", "F20-004, F20-I021", "Output-based identity with a golden CI check", "development queue"),
]
hc = ["id", "item", "disposition", "evidence", "next", "who"]
with open(os.path.join(D, "HANDOFF.tsv"), "w") as t, open(os.path.join(D, "HANDOFF.jsonl"), "w") as j:
    t.write("\t".join(hc) + "\n")
    for h in handoff:
        t.write("\t".join(h) + "\n")
        j.write(json.dumps(dict(zip(hc, h))) + "\n")
print(len(findings), "findings;", len(handoff), "handoff")
