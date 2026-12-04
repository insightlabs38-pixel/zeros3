# F18 patches

Base for every patch: `48f26a382e7d17e25d8c103a8df2f68284f38b4a` (DF31 close; `zeros3.go` sha256 `ee47a34d...`).
Each applies with `git apply --check` to a pristine detached worktree of that commit and builds with Go 1.27.0
(checked 2026-12-04T04:21Z). None is integrated; a patch tested on 48f26a3 is not claimed to apply to a later head.

## F18-001_adaptive_soft_limit.patch (candidate; finding F18-001)
- Scope: `runAuthority` only (the `authority` CLI commands), one goroutine started when the CLI sets the
  `-max-memory-mib` soft limit itself (not when `GOMEMLIMIT` is set). Every 100 ms it reads the live heap and GOGC
  from `runtime/metrics` and raises the soft limit to live x (1 + GOGC/100), never below the flag; it lowers it again
  when that falls by more than a quarter. 19 added lines; no format, plan or on-disk change.
- Before/after: `code/run_matrix.sh bin/zeros3-base STORE OUT 'default||' 'limoff|GOMEMLIMIT=off|'` and
  `code/run_matrix.sh bin/zeros3-adapt STORE OUT 'adapt||'`; evaluate with `code/holdout_eval.py` (H-1, H-2).
- Evidence: dev 374 -> 67.5 CPU-s at identical plan and bytes (raw/matrix-adapt.jsonl); frozen holdout 343.6 -> 63.1
  CPU-s, no-limit 59.4, RSS 705 vs 734 MiB (no limit) and 589 MiB (CLI default) (raw/holdout.jsonl).
- The measured binary (`zeros3-adapt`, sha256 8f433a1a...) was built with the new function placed between
  `runAuthority`'s doc comment and its declaration; the published patch moves the function above that comment
  (same statements; only line numbers differ).
- Missing production gates: unit test of the limit's behaviour; `-race`; the other heavy commands (migrate, repack,
  verify run under the same policy, F18-I015); a host with less RAM than the live heap (the process now grows to its
  live heap instead of collecting); a decision on what `-max-memory-mib` promises operators (a GC hint or a hard
  budget, F18-I002).

## F18-research-hooks.patch (research tooling, default off)
`code/zeros3_f18hook.go` (discovery hooks `ZEROS3_F18_HOOK=prev1|next1|prevN|nextN|plan`, peak-heap profile),
`code/zeros3_f18prof.go` (CPU profile) and one line in the optimize case. Builds `zeros3-hook`.

## F18-research-gate.patch (research flags, default off)
The hooks patch plus `code/zeros3_f18gate.go`: `ZEROS3_F18_GATE=est<K>|loc` (estimate gates on trial encodes),
`ZEROS3_F18_ADDNEXT=N` (nearest newer same-key versions added to discovery), `ZEROS3_F18_ADDROOT=1` (the key's
forced root added to discovery, F18-010) and `ZEROS3_F18_LEVELSTART=1` (one more search start per partition of 2..8
nodes, F18-004). Two lines in discovery, two in `memOpts`, one in `searchGroups`, two report lines on stderr. Builds
`zeros3-gate` (sha256 437dd0e5...). With every flag unset the plans equal the base binary's (dev and holdout default
lanes). Missing production gates for ADDROOT and level start: unit tests, a planner-wide decision on the extra start's
budget (4,096 selections, MaxEvals/8 local search), partitions above 8 nodes, a fresh holdout beyond H2.
