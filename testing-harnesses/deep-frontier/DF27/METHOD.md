# DF27 method

## Native path under test

`serve -maintenance optimize` (`zeros3.go` §13d4). Commits call `optSched.note` from `objSetCK`; the
maintenance runner goroutine runs `optimizeDue` (a scoped `AuthorityOptimize` slice with `Apply`, then a
reclaiming `maintainOnline` pass if records changed) and its ordinary passes. Lanes call the same
`optSched`/`maintRunner` code; only the clock differs (virtual in `TestDF27Lifecycle`, real elsewhere).

## Lifecycle lanes (`TestDF27Lifecycle`)

DF20 histories (dev: TypeScript, grep tar, mime-db, 24 releases, 171 MiB; held-out: caniuse JSON, GNU sed
tar), stagger 4, one epoch = one virtual hour, signed PUTs through the in-process HTTP server, production
store defaults (no binary manifests, no record groups). After each epoch's PUTs: every due slice, then the
hourly maintenance pass (`df20Maint`: gc, repack, raw recompression, unlimited rewrite budget) unless idle.
After the last epoch: pending work is drained (equal final work), history pruned to 2 versions, a final pass,
deep verify, every retained version read back exactly. Optimizer policy: `authority optimize -apply`
defaults (`defaultServeOptimizePolicy`), slice budget 256 MiB.

Policies: `none` (maintenance only), `eager` (settle 0), `quiet` (settle 2 epochs, no bound: DF20's rule),
`bounded` (settle 2, max delay 3: DF21's harness rule, now native), `deferred` (drain only).

Metrics: store allocation after each epoch's background work (`st_blocks`×512, plan cache excluded and
reported separately), `byte_epochs` = Σ over epochs, peak (cache included), final store and cache,
device write amplification (`/proc/self/io` write_bytes − cancelled, ÷ logical), foreground and background
process CPU, drain CPU, slices, oldest pending age.

## Frozen rules (written before any lifecycle lane ran; settle 2 / max delay 3 come from DF21, not tuned here)

Both sets must pass each rule; held-out is not used to change anything.

1. **Storage:** `bounded` mean store ≤ 0.85× `deferred`'s.
2. **CPU:** `bounded` background + drain CPU ≤ 0.60× `eager`'s.
3. **Service:** `bounded` oldest pending age never exceeds max delay + 1 epoch (no starvation).
4. **Final work:** `bounded` final store ≤ 1.05× the smaller of `eager` and `deferred`.
5. **Correctness:** every lane deep-verifies, reads back exactly, scheduler failures 0.

## Foreground lane (`TestDF27Foreground`)

Dev histories as 24 distinct keys, 4 signed readers (whole GET or random 64 KiB range, SHA/length checked)
for 90 s on 4 vCPU; the scheduler's whole-store backlog becomes due at 10 s. Phases: before, during (a slice
or pass running), after convergence. Lanes: `idle`; `sched` without yield; `sched` with the adaptive
background yield; `sched` with 32 MiB slices and duty 50%.

6. **Frozen foreground rule:** with adaptive yield, whole-read p99 during optimization ≤ 2.0× the
   before-phase p99. Without yield is reported, not ruled.

## Correctness tests (root suite)

`TestDF27SchedulerRules` (virtual clock: reconstruction, settle, max delay, change during a slice, deferred
work and duty gap, failure backoff, bounded table), `TestDF27OnlineOptimizeChurn` (signed PUT/GET/DELETE
during slices and passes, restart reconstruction converges with nothing published),
`TestDF27ShutdownDuringSlice`, `TestDF27KeptRecordDepth` (optimizer regression).
