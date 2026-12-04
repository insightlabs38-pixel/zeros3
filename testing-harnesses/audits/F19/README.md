# F19: write-time representation and ingest-to-optimize economics

**Verdict: NEGATIVE_WITH_EVIDENCE.** Source pin `195bb29` (DF32 close); audit branch `audit/df-f7-f14`, this
directory only; no writes to research/next, main or audit/dot. No engine source changed (build-tagged test files).

## Answer
Can work done when an object arrives capture much of the optimizer's eventual benefit and **avoid** the later work?
In DF32: **capture partly, avoid no.** An arrival-time reverse delta (the archived predecessor encoded against the
arriving version, newest stays CDC) publishes 45-48% of the deferred benefit on whole stores (37-62% per family)
when the object lands, at 0.17-0.80x the deferred CPU (frozen H1 PASS, F19-001). But the later optimize pass costs
as much as before (0.84-1.02x; frozen H2 PASS as predicted, F19-002): every pass re-plans every in-scope
content, so write-time work moves the benefit earlier and raises total CPU (1.2-3.0x). It cannot sit before the
acknowledgement either: one encode takes 0.1-3 s for a 1-10 MB version against a 0.4 ms PUT (F19-004).

What did avoid later work is a **verdict**, not an encode: a bottom-128 MinHash of the arriving bytes (3 ms/MB)
scores unrelated overwrites 0 and real versions >= 0.117 (F19-005). Leaving families it settles as unrelated out of
the deferred pass cut holdout optimize CPU 16% at identical bytes (exploratory, after the holdout; F19-009).

The incremental lanes exposed a defect in today's online maintenance: **path dependence** (F19-003). States built by
incremental passes (the DF27 epoch analog included) plan 47-77% more bytes on some families than a from-CDC plan of
the same contents (dev esb-elf, holdout ng-mjs, pdfw-js), and the offline pass never leaves them; dev ends +8.4%
above Sopt. `authority revert -all` + optimize repairs it to Sopt on both splits. On other families incremental
planning beats from-CDC by 4-11%, so the fix is to evaluate both starts in the optimizer (handoff F19-H02).

## Holdout (rules frozen at 5b819a3 before the fetch)
H1 capture PASS (45.0% at 0.17x, on a benefit of only 1.05 MB, 1.8% of the store); H2 no avoidance PASS; H3 lock-in
on pdfw-js under pruning FAIL (it appeared on ng-mjs without pruning and on pdfw-js re-root instead); H4 admission FAIL
as written (all 136 controls gated, but also the two swc-node overwrites, where the deferred pass finds 0 bytes too);
H5 exactness PASS (every current and retained version, every drain, both splits); H6 re-root FAIL (1 of 3).

## Severe findings
- **F19-011 HIGH (recheck of F8-002): still reproduces at 195bb29.** A filesystem copy of a remote-tier store
  restored after the original's prune and remote collect reads 2 of 6 acknowledged objects as missing. Owner
  decision pending (F19-H01).
- F14-001 and F8-001 (CRITICAL) stay fixed: remote collect refuses and deletes nothing (F19-012).
- No new CRITICAL or HIGH finding from F19's own work.

## Files
DECISIONS.md (decision table); FINDINGS.tsv/.jsonl (F19-001..013); HANDOFF.tsv/.jsonl (F19-H01..H08); IDEAS.md
(F19-I001..I015); HOLDOUT.md; RECONCILIATION.md, METHOD.md, REPRODUCE.md, STATE.md; code/ (trace generator, in-process
lane harness, drains, analyses); raw/ (receipts, plans, input manifests); MANIFEST.tsv.

## Limits
One 4 vCPU host, single runs (about +-5%, up to 9% seen); stores of 78-155 MB logical with small optimize benefits on
the holdout; arrival actions measured synchronously in process (no deferred-worker queueing, concurrency or crash
cut points); the exclusion and repair arms are post hoc; the swc-node binaries were 10.7 MB, so the windowed encoder
path above 32 MiB was not exercised.
