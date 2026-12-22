# F48 frozen plan (written before any held-out store was built)

Pin research/next 7d140c33 (engine blob ed6336f9). Candidate = pin + patches/0001-0004 (cand branch f48-cand,
binary built from it). Dev families (tuned on): zlib, libuv (20 versions each), zs3 (this repository's research/next,
24 versions, 148 MB store). Dev changed one thing after measuring: seal no longer runs the logical reachability scan
(60% of seal time on zs3); exactness rests on the hashed inventory, as for a `cp -a` of a stopped store.

Held-out families (chosen now, built after this file is pushed): curl and nginx (first-parent history, 24 versions
each, keep-last 3, one snapshot per version) and SYN, a SYNTHETIC adverse control (high-entropy objects, many small
objects, churn; labelled synthetic everywhere). Three rotated rounds per arm on one host; arms never run concurrently.

Arms: shipping (code/ship.py) full, delta, changes, replicate; handoff (code/handoff_bench.py) cp, cpdeep, managed
(DF38/DF119 backup create + owner restore against a lab remote, no offloaded packs), seal, sealmove, logical.

Correctness definitions: exact = the destination's bucket or snapshot equals the per-step oracle (key -> SHA-256 of
the bytes written) and `verify -deep` of the destination is clean; a physical handoff is also exact only if the
destination's journal is byte-identical to the source's.

## Hypotheses and bars (scored on held-out only)
- H1 exactness: every handoff arm except logical is exact with an identical journal on every trial; logical is exact
  on the bucket. Any miss fails H1.
- H2 fence: after every seal trial the pin binary refuses the source (unknown feature "handoff").
- H3 cost: on the largest held-out store, median sealmove wall <= 0.6x managed and <= 0.6x cpdeep; median seal (copy)
  wall <= 0.75x managed; sealmove device writes <= 0.55x managed. Medians over 3 rounds; A/A spread of each arm reported.
- H4 shipping: full, delta, changes and replicate are exact at every step; total changes-only artifact bytes <= delta
  artifact bytes per family.
- H5 repair from the sealed source: after sealmove, deleting D's largest pack and running `repair -from` the sealed
  source served read-only leaves D deep-clean and oracle-exact on every trial.
- No bar (reported): logical promotion time and bytes vs physical handoff; B allocated bytes per shipping arm.

## Not claimed
One host, one file system, loopback. A separate directory is not an independent failure domain; process kill and
in-process panics are not power loss. No final DF gates. The handoff claim is a single-lock-domain detection, not
consensus: two adopters that both cannot reach the source can both adopt (tested and documented).
