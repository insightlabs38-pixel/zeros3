# DF54 ledger

## Pins
- Source: research/next 8d660e0d (DF53 close, DF53_PARTIAL); engine zeros3.go sha256 prefix 2be3f56d
- Frozen main 2ac9caba (untouched). Toolchain go1.27.0.
- Run token: c220ae879037994e18219dca03b8ff21 (claimed 2026-12-08T05:38:56Z, lease 45 min)

## Milestones
- 2026-12-08T05:38:56Z claim (lease until 2026-12-08T06:23:56Z)
- 2026-12-08T05:43:16Z heartbeat: Phase A signed-S3 lane running (engine 2be3f56d, RustFS 1.0.6 gnu zip 4f0bf3fe, restic 0.17.3 5097faed) (lease until 2026-12-08T06:28:16Z)
- 2026-12-08T05:53:44Z heartbeat: Phase A DF28 lane + 14-epoch lifecycle lane done (raw pending); attributing online maintenance (lease until 2026-12-08T06:38:44Z)
- 2026-12-08T06:07:47Z heartbeat: candidate D54-D2 (scoped slices never complete for plan-cache eviction) screening; D54-D1 dropped (lease until 2026-12-08T06:52:47Z)
- 2026-12-08T06:19:26Z freeze h54 (FROZEN.md) before any h54 fetch; candidate engine 8380f482 (D54-D2 + D54-D3); TestDF54* PASS,
  mutants 4/4 killed; focused DF24/27/28/37/41/45/49/50 PASS (lease until 2026-12-08T07:04:26Z)
- 2026-12-08T06:24:42Z h54 R1-R7 PASS (raw/h54/rules.txt): maint CPU 0.423, auth bytes 1.0000, RSS 0.881, byte-time 1.055 (lease until 2026-12-08T07:09:42Z)
- 2026-12-08T06:33:14Z dev14 matched lane (raw/dev/dev14-*.jsonl): maint CPU 173.1 vs 240.9; final engine dd7524ab = 8380f482 + source map
  line numbers only; fast PASS (raw/fast); root-qualify next (lease until 2026-12-08T07:18:14Z)
- 2026-12-08T06:53:18Z root-qualify PASS on dd7524ab (git 9d2fd646; test binary 22025d3e, production b48d0d1d): 2322 = 2074 pass +
  248 policy skip; +2 TestDF54*, none removed, no status change; costs refreshed (Q_UPDATE_COSTS=1); authority running (lease until 2026-12-08T07:38:18Z)
- 2026-12-08T07:09:06Z authority attempt 1 (test binary 22025d3e) FAIL in the hook lane (raw/authority-attempt1): TestDF54SweepAfterRemoval
  (premise: under retire-all the first pass collects bodies the optimize replaced = a removal; test now settles the
  store first, invariant kept, 5/5 under hook, mutants 4/4), TestFB03_ConcurrentSinksLinearizable (known hook flake:
  DF53 5/20, DF54 8/20 same signature and chunks, normal 0/20; raw/flakes), TestFB10JournalCursorAndBenignX14 (known
  load-sensitive, DF43 ack; isolated hook 0/20 both). Native lane PASS 109 + 11. Requalifying (lease until 2026-12-08T07:54:06Z)
- 2026-12-08T07:18:57Z root-qualify attempt 2 PASS (test binary 0a5be05c, production b48d0d1d, git 5568a460): 2322 = 2074 + 248;
  costs refreshed; authority attempt 2 running (lease until 2026-12-08T08:03:57Z)
- 2026-12-08T07:41:06Z authority attempt 2 (test binary 0a5be05c): hook 1964 + 237 + 1 fail TestB4InFlightPutAcrossPass (b4_test.go:354,
  known hook timing flake; DF53 3/60, DF54 4/60 under hook + load, raw/flakes/b4.txt; run 1 evidence raw/authority-attempt2-run1);
  same command rerun with Q_ACK=raw/ack-authority.tsv (one prior-failure): PASS hook 1965 + 237, native 109 + 11;
  G1 ledger exit 0 (316 tests, 36 invariants). Targeted race next (lease until 2026-12-08T08:26:06Z)
- 2026-12-08T07:46:43Z targeted race PASS (73: 68 + 5 skip, 0 DATA RACE; raw/race); static PASS (raw/static.txt); baseline-normal.tsv
  refreshed from raw/qual/summary.tsv; close DF54_PARTIAL, lease released

## Reconciliation (predecessor DF53_PARTIAL, 8d660e0d)
DF53 HANDOFF proposed first-pass work (D53-I1 index reuse, D53-I2 trial pricing, D53-I5 nested reads, R7 GC pacing),
all measured offline. DF54's integrated lanes showed the one-shot pass already at 105.6 CPU-s on the DF28 lane (DF28:
393). The larger present cost was the *online* steady state: ~50 CPU-s per release epoch. The first slice of every epoch
missed the plan cache for every node, so the plan shifted to the online lifecycle. D53-I2 survives as D54-I1, the top
residual. The DF48 compact memo stays rejected (not revisited). The F20/F21 audit carry-forwards (F8-002 etc.) were not
touched by DF54's paths. The DF38 backup and DF40 journal contracts are unchanged.

## Decisions
| ID | decision | evidence |
|---|---|---|
| D54-A1 | Phase A: DF28 lane + controls reproduced, plus a new 14-epoch online lifecycle lane | raw/phaseA |
| H54-1 | rejected: warm/unbounded online slices (no CPU gain, RSS 1.27 GB) | raw/dev/screen5-base-workmib.jsonl |
| D54-D1 | rejected: whole-read digest overlap (5-8%) | code/negative |
| D54-D2 | adopted: scoped slices are never complete for plan-cache eviction | TestDF54ScopedSliceKeepsOtherFamilies, h54 |
| D54-D3 | adopted: whole-store sweep after a pass that removed manifests/bodies | TestDF54SweepAfterRemoval, h54 |
| D54-Q1 | one prior-failure ack (B4 hook flake), evidence-backed | raw/ack-authority.tsv, raw/flakes/b4.txt |

## Identities
Final zeros3.go dd7524ab (frozen h54 candidate 8380f482 + source-map line numbers); production binary b48d0d1d;
test binary 0a5be05c (root/authority), race binary 197c5d00. h54 binaries: raw/h54/binaries.txt.
