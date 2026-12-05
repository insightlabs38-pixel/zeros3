# F21: long-horizon physical redundancy retention

**Verdict: NEGATIVE_WITH_EVIDENCE**, scoped to the F20 gate's step 1 (exclusions below). Source pin `a87a40f`
(DF39 close), pristine; audit branch `audit/df-f7-f14`, this directory only; no writes to research/next, main or
audit/dot; no engine source changed (one build-tagged applier/reader in `code/`).

## Answer
Does keeping pruned content let later arrivals be stored for less, so the same budget buys more? **Not in one store
at one price per byte.** F20's strongest lead was a reservoir of pruned natural bases for maintenance-line releases
(keep-last-2 prunes the base of 132 of 3,673 npm releases). Step 1 replayed 96 of them on the real engine, with the
rules frozen before any download. The natural base does make arrivals cheaper: 22.2 MB instead of 33.4 MB with the
best live base the optimizer found (34% less, 3.8% of the changed bytes). But holding the bases costs 32.9 MB,
about what the arrivals would have cost anyway, because a base and its arrival are near copies. Per arrival the
saving was 0.40x the holding cost at the median and 0.94x at most; after the arrival the store with the base was
larger in all 96. Byte-time B = -0.29 GiB-months and optimize CPU +0.124 h: the frozen byte-time clause fires at
every price ratio in the panel, so step 1 closes NEGATIVE and nothing beyond it was built (F21-001, F21-002).

The reason is general (`RETENTION_MODEL.md`, F21-003): rebuilding b from what is live and then v from b is itself a
way to rebuild v, so holding b costs at least what it saves; for content-addressed chunks this is exact. An
independent LZMA coder agrees (saving 13.1 MB vs holding 16.5 MB; saving never exceeded holding in 96 of 96; F21-005), and so does the archive pricing profile (B -0.27 GiB-months, store larger after the arrival in 96 of 96; F21-007). Retention
can still pay only through a price difference (a colder tier, an already-protected copy), avoided work (transfer,
encode), coder limits, or separate stores; none was shown here, and retention cost more CPU (F21-004).

All lanes read back exact: 55,316 current and history versions, history-only bases included (F21-006).

## Severe findings
None new from F21. F8-002 HIGH (a restored store copy reads acknowledged objects as missing) is carried (F21-H03).

## Exclusions (not done, not claimed)
Remote tiers, transfer and request costs; tier migration; repack/GC layout preservation (prompt C.3); persistent
dictionaries and representation reuse (C.2); online maintenance paths, concurrency, purge and protected-root tests
(D); the gate's step 2 (bounded reservoir, holdout of other packages); per-key keep-N layouts; typescript beyond two
sampled members. The bound covers the byte question for all of them in one tier; their work costs are open.

## Files
RETENTION_MODEL.md, RETENTION_TRACE.tsv (liveness, prune, arrival and release events with both lanes' bytes),
DECISIONS.md (decision table, gap to production, DF46/47 ranking), FINDINGS.tsv/.jsonl (F21-001..007),
HANDOFF.tsv/.jsonl (F21-H01..H05), HANDOFF_F20_F21.md, IDEAS.md (F21-I001..I010), STEP1_RULES.md (frozen),
RECONCILIATION.md, METHOD.md, REPRODUCE.md, STATE.md; code/; raw/; MANIFEST.tsv.

## Limits
One 4 vCPU host, one run per lane (about 8 KiB allocation noise per store); hold times from registry publish dates
(the oldest express dates are import artefacts); the step-1 byte-time counts only bases that were later used, which
favours retention. By payload bytes alone the store with the base was smaller after 2 of 96
arrivals (12 and 32 KiB; 1 of 96 under the archive profile), while total allocation was larger in all 96.
