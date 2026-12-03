# F10 method

## Pins

- Audited source: `a477f50ae4690b6bc0aea6e84c337c9c3a4d3e7f` (DF26 tested engine; `zeros3.go` sha256 `868965b4…7774`). Provisional research/next `540ea4b` (DF27 active) was triaged by source only: `room()`/`finish()` and `rgDefaultModel` are unchanged there.
- Toolchain: Go 1.27.0 linux/amd64 (`/usr/local/go`). Host: 4 vCPU, 15 GiB RAM, ext4 on virtio, no swap. Load near 0 at start. An F9 audit session runs on the same campaign; its compute may share the physical host. Lanes report per-process CPU and `/proc/self/io` counters, which co-tenancy does not change; wall times are used only where stated.
- Builds: detached worktrees, never the audit branch engine. `src-a477` = pristine + `code/` overlays; `patch-wt` = + F10-001; `patch2-wt` and `applycheck` = + F10-001 + F10-002 via `git apply`.

## Classification of evidence

| Kind | Used for |
|---|---|
| Real engine behaviour, reproduced | F10-001 (unit regression + DF20 lifecycle lane + generated scale ladder), F10-002 (signed HTTP PUT on a tmpfs), F10-003 (engine cache type driven directly, no remote), lanes, memory cgroup lanes |
| Source inspection | eviction paths, `cacheSpare`, `spaceGate`, CLI `-max-memory-mib`, remote cache accounting, `rgDefaultModel` history |
| Model / arithmetic | budget exhaustion points (upgrades × generation size), extrapolations, labelled as such |
| NOT RUN | real cloud, real remote GET cost, cold-read rescale (would need dropping the shared host's page cache), full root suite, power loss, GNU-hosted DF20 families |

## Harnesses (code/)

- `fetch_npm.py`: fetches the npm-hosted DF20 fixtures (typescript-js, mime-json, caniuse-json) and checks wire and object SHA-256 against `DF20/fixtures.tsv`. ftp.gnu.org is refused by this session's egress proxy (403) and no mirror is used, so grep/sed families are absent.
- `zeros3_f10_lifecycle_linux_test.go` (`TestF10Lifecycle`): DF20's lifecycle (signed HTTP PUTs, eager whole-store optimize, incremental placement) plus: an allocation ledger per top-level directory after every phase (`st_blocks*512` and logical bytes), the optimizer's `PlanReuse` and planned bytes per pass, plan-cache entries used vs unused by the pass (mtime ≥ pass start), per-epoch retention (prune to KEEP + online maintenance), quiet epochs, a reopen, and a simulated executable upgrade (`rgExecSum` replaced, which is what a rebuilt binary does to every key).
- `run_lanes.sh` + `summarize.py`: lanes run one at a time through `DF20/run.py` (receipts with revision, source hashes, wall, CPU, peak RSS).
- `zeros3_f10_scale_linux_test.go` (`TestF10Scale`): DF24's generated ladder (192 KiB b5Text, 3 versions per family) with I/O and a CPU profile per unchanged pass and repeated simulated upgrades at a given budget.
- `zeros3_f10_space_linux_test.go` (`TestF10SpacePressure`): small dedicated filesystem (128 MiB tmpfs), two stale cache generations, a filler file to floor + 1 MiB, signed 2 MiB PUT, then passes and a cache-only delete. `ZEROS3_F10_SPACE_EXPECT=yield` turns it into a regression check.
- `zeros3_f10_remotecache_linux_test.go` (`TestF10RemoteDiskSlots`): puts pages into `remoteDiskCache` directly (as `fill()` does after a GET) at strides 1–64 and at a 4 MiB bound; compares accounting with `st_blocks`.

## Lanes

Families typescript-js + mime-json (dev), stagger 4, 12 arrival epochs + 2 quiet epochs, then retention (prune to 2 + maintenance) and one more unchanged pass. `retain` keeps every version until the end (DF20/DF24 shape); `churn` prunes to 2 every epoch, upgrades the executable before epoch 6 and reopens the store after epoch 9. Budgets: default 256 MiB, 24 MiB, 8 MiB, off. Memory lanes: `retain` inside a cgroup-v1 memory limit (512 MiB without GOMEMLIMIT; 512 MiB with GOMEMLIMIT=448MiB; 384 MiB with 320MiB).

Write accounting: `write_bytes − cancelled_write_bytes` from `/proc/self/io` (device writes the process dirtied, including disposable caches), per phase. DF17 check: `planned_write_bytes` of each applied pass vs that pass's device writes minus the plan-cache bytes it wrote, on cache-off lanes.

## Limits

- Two authentic families (typescript-js, mime-json), not DF24's seven: the lanes reproduce DF24's ratios (optimize CPU 0.22×, write amp 1.13 → 1.53), not its absolute figures.
- Generated scale families only for the ladder; not authentic data.
- One host and filesystem (ext4; tmpfs for the floor test). No other filesystem block size measured.
