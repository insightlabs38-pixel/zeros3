# DF241: lifecycle of generations (section 16zs4) and S3 transitions as tiers

Pin: research/next 04a60687 (DF236-239 integrated). Candidate: research/df241 at DF241_READY, zeros3.go blob a4d0c6f1 (STATE).
Selected (STATE has the cost map and the comparison): rules that end generations of volumes, file trees and record collections by
age, kept in GENERATION_RULES.json beside the store; `zeros3 lifecycle generations put|get|delete|plan|run|status`,
/_zeros3/v1/lifecycle/generations, discovery `generation_lifecycle` 1; `serve` runs them at midnights UTC beside DF203's pass.
A rule selects by root, owner and kind, or all (the most specific wins): `noncurrent_days` after the next generation was published,
`newer_noncurrent` kept. A plan names each generation that ends, each due one that stays with its hold (capture, capsule, view or
reader, branch base, pool: the sets retention consults, now named), and the bytes ending them releases, measured by the usage scan
with the ending generations as one owner. `run -plan` is bounded by the plan (only what it names, at the commitments it saw, that
the rules in force still end), by -max, and restartable. Rules travel in recovery plans, handoffs and metadata protection.
Supplementary: S3 Transition and NoncurrentVersionTransition to STANDARD_IA/ONEZONE_IA (warm) and GLACIER_IR (cold) are the tier
policy (13f): the resolver gets each root's age and size (retained versions by the time they were retained, which the scan's root
log now carries), colder of file rule and due transition, hottest chunk wins; graph, mark and scan agree (TestDF241Transitions).
GLACIER, DEEP_ARCHIVE, INTELLIGENT_TIERING and NewerNoncurrentVersions in transitions are refused (501). Listings, HEAD and GET show
the class; lifecycle plans count objects and versions per class. Store feature `lifecycletransition` with the first such rule.
Dependencies (third item): no workspace gap was found (a workspace applies after its capture is pruned); holds are consulted, not
duplicated, so derived state (DF238 branch bases, derivations' captures) and consumers (views, readers, pools) keep what they need.

Lab (tag df241lab, code/HOLDOUT.md fixed first; raw/lab.md, lab.jsonl): 14 pip and 14 setuptools sdists from PyPI with their upload
times, 4 roots (tree, fork, owned and captured tree, volume of tars), 122.9 MB. 7 of 8 expectations met:
- The plan ends 33 generations, keeps the branch base and the captured one by name; released unique 70,275,745 bytes = the closures
  of all generations (independent, exact). After the run the directory equals a Python model of the rules; 11 exports byte-equal.
- E4 missed as written: gc + default repack gave back 67.5 MB of 70.7 MB; 3.2 MB stays in packs over 50% live. Full repack: 70.74 MB.
- Operator: 5 commands, 0.41 s, vs the incumbent's 60 (retain -keep N needs a show of every generation to learn its time); same
  result, but retain has no dry run, no figure and keeps holds without a word. Run -max 4 ten times reaches the same state.
- Transitions, two days on: cold tier 40,133,022 bytes for 40,090,582 of GLACIER_IR versions; rebalance 0.29 s.
Costs, same-host interleaved (raw/ab.jsonl, 7 rounds, 80,000 roots; candidate binary from before the cost fix below, whose
scan code is unchanged): tier rebalance pin 0.378 s, A/A 0.365 s, candidate 0.373 s without rules, 0.413 s with transition rules
(+11%); gc 0.315/0.338 s pin vs 0.333 s. Plans and runs over many trees (raw/plan-roots.txt): reading every head for each tree made
2,000 trees take 93 s to plan and 181 s to run; holds are now read once per plan and retention keeps one snapshot per run, used
only while nothing was published since: 1.4 s and 3.5 s, same decisions, all 200 branch bases kept.
Regression (raw/tests.txt): 252 tests of the changed paths in normal and retire-all; TestDF201Serving and TestDF236RecordsOnline
fail intermittently at the pin too with the same messages (pin 5/20 and 4/20, candidate 6/20 and 4/20): not introduced, not fixed.
Race x3 on DF241 and DF238 retention tests, DF203 and DF117 under race; 7 planted defects caught, one after a test for a fork
made during a run was added (raw/mutations.txt).
Found here: sdists give every file the time 1970-01-01, so `sync` without -checksum kept PKG-INFO of 26.2.1 in 26.2.2 (IDEAS).
Limits: generations have no tier field (the selected scope had one; S3 transitions only); the branch-base loop is quadratic in
trees in memory (1.4 s at 2,000); a plan made beside a server does not see its readers
(the run does); no GLACIER restore semantics; transitions count from midnights UTC like S3's; no per-owner endpoint.
Handoff to DF243: source map row 16zs4 added (producer sums and test costs left to the integrator); new tests TestDF241* (each
under 1 s, raw/tests.txt); the lab test needs -tags df241lab and is in no suite.
