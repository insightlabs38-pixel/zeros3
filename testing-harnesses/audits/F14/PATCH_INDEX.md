# F14 patch index

Every candidate patch on `audit/df-f7-f14`, checked with `git apply --check` (forward, then reverse
for "already in") at the DF27 close and two provisional DF28 heads (`raw/patch_apply_matrix.txt`,
`code/apply_matrix.sh`). None is applied anywhere by an auditor. "Stacked" patches need their
predecessor first.

| Patch (sha256 prefix) | Finding, sev | Base | e8e86c5 | 57b83ea | a8fc90b | Disposition |
|---|---|---|---|---|---|---|
| F14/F14-001_collect_requires_reachable_store (32c513f7) | F14-001 CRIT | e8e86c5 | applies | applies | applies | **Integrated by development at `8915546` (DF28 active) while F14 ran; confirm in DF28's close.** 9 engine lines + test; verified before/after on the real binary, focused remote suite and `-race`, and at both DF28 heads. |
| F8/F8-001_collect_fail_closed (9ee7d8ce) | F8-001 CRIT | a477f50 | in | in | in | Integrated verbatim in DF27 `5b650e5`; real-binary recheck passes. Done. |
| F7/F7-002-feature-header-fail-closed (89803f15) | F7-002 MED | 6e24966 | in | in | in | Integrated verbatim in DF27 `5b650e5`. Done. |
| F12/F12-001 (d0a765df) | F12-001 MED | e8e86c5 | applies | in | in | Integrated in DF28 `57b83ea` (provisional); confirm at DF28 close. |
| F12/F12-002 (c5e9030e) | F12-002 LOW | e8e86c5 | applies | in via F12-004 | in via F12-004 | Reverse check conflicts only because F12-004 edits the same lines; `TestF12CloseReleasesRemoteClient` passes at 57b83ea. |
| F12/F12-004 (5a1dc18e), stacked on F12-002 | F12-004 MED | e8e86c5 + F12-002 | stacked | in | in | Integrated in DF28 (provisional). |
| F10/F10-001_plan_cache_reclaims_unused (2aef1e8f) | F10-001 MED | a477f50 | applies | conflicts | conflicts | **Superseded** by DF28's own `finish(complete)`; F10's regression test passes at 57b83ea. Keep the test. |
| F10/F10-002_plan_cache_yields_at_floor (a34507c8), stacked on F10-001 | F10-002 MED | a477f50 + F10-001 | stacked | conflicts | conflicts | **Superseded** by DF28's space-gate trim (the "full fix" F10 named). F10's tmpfs test must be rewritten: its 507 precondition no longer occurs. |
| F11/P1-refresh-normal-costs (e9d237f9) | F11-001 MED | e8e86c5 | applies | applies | applies | Take with P2 at the next DF close; refresh costs at each close. |
| F11/P2-t1run-unknown-cost-guard (79b9348d) | F11-001 MED | e8e86c5 | applies | applies | applies | Take with P1. |
| F11/P3-gofmt-fb12-records-test (a0006a36) | F11-002 MED | e8e86c5 | applies | applies | applies | Take now; also gofmt `zeros3.go` at DF28 (provisional regression). |
| F11/P4-b8bench-cmp-or (3a787266) | F11-004 LOW | e8e86c5 | applies | applies | applies | Take now; the `df15framing` lane is also broken (undefined `xdEncodeOpsFramed`), not covered by any patch. |
| F11/P5-fuzz-xdelta-small-seeds (fed219a5) | F11-006 LOW | e8e86c5 | applies | applies | applies | Take with `-fuzzminimizetime 1x`. |
| F11/P6-race-aware-timing (470ba9b6) | F11-008/009 | e8e86c5 | applies | applies | applies | Take; FB08 still fails under `-race` at 57b83ea. |

Risk notes for Claude's review:
- F14-001 refuses collect store-wide while any live data is missing or damaged (as local GC does). That can block collection on a store with unrelated damage until it is repaired or the damaged objects are removed; the refusal names the counts and says to run verify. Its scan costs a non-deep verify; not measured on large stores.
- F12-004's handle cap and DF28's plan-cache trim both run in request paths; check their latency under load at DF28 qualification (F14-002).
- F9 and F13 published no patches by design: every lever they found changes the stored format.
