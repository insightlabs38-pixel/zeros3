# F12 candidate patches

Reviewable artifacts only. Nothing here is applied to research/next or main.
F12-001 and F12-002 are against `e8e86c5` (zeros3.go identical to the qualified `fcc250c`)
and apply independently; F12-004 touches the same disk-cache functions as F12-002 and is
stacked on it (base: e8e86c5 + F12-002.patch). All are standard-library-only and keep the
engine single-file.
The full test suite was NOT RUN for either patch; only the focused tests below.

| Patch | Finding | sha256 | Files |
|---|---|---|---|
| F12-001.patch | F12-001 (MEDIUM) | d0a765dfc7ab269cfb80c734147598354f023a078eb3c95fdb973fea5afdd52d | zeros3.go, zeros3_f12_price_test.go (new) |
| F12-002.patch | F12-002 (LOW) | c5e9030ec7c54ca16eaf563215af622844229586b150fd25fd91edffd89d5bda | zeros3.go, zeros3_f12_close_linux_test.go (new) |
| F12-004.patch | F12-004 (MEDIUM) | 5a1dc18e3ce386c0e930b85955933730c56b94b95afbb1ae54aee6957f0ff7e3 | zeros3.go, zeros3_f12_diskcache_linux_test.go (new); applies on top of F12-002 |

## F12-001: keep verified chunk prices across optimizer passes

- Scope: `Store` gains `prices chunkPriceMemo`; `physChunk` prices raw packed and loose
  chunks through `Store.contentPrice` instead of `casRead` + `packPriceLen` each time.
  The memo is keyed by chunk SHA-256 (content address, so a price never goes stale for
  intact content), holds two generations of at most 2^17 entries each (estimated 6 MB each, 12 MB at most; not measured),
  and `chunkPriceMemoEntries = 0` turns it off. No format, record or API change.
- Why: a DF27 slice scoped to one family re-read and DEFLATE-compressed every raw chunk in
  the store to price the out-of-scope references (89-91% of its CPU, raw/slice/profile/).
- Before (raw/slice/scale.jsonl, f12.test 098d744c...): unchanged one-family slice at
  1024 / 4096 contents: 0.647 / 2.706 s CPU, 34.9 / 139.3 MB read. Whole pass 1.056 / 4.319 s.
- After (raw/patch001/scale_patched.jsonl, f12p.test fa6dc33c...): 0.090 / 0.325 s CPU,
  1.04 / 4.40 MB read. Whole pass 0.435 / 1.825 s. Same change counts (1 scoped, 13 / 52 whole).
- Differential test `TestF12PriceMemoPlansIdentical`: memo off, cold, warm and a 3-entry memo
  that turns over every few chunks give identical Changes, CDCOnly/Current/Planned states,
  Nodes and Options, whole-store and two-family scoped, before and after an applied pass and
  a new version. Floats are compared to 12 significant digits because the unpatched engine
  already varies in the last bits from run to run (F12-003).
- Regression test `TestF12ScopedSliceReusesPrices`: second scoped slice reads 8.79 MB with the
  memo off and 0.18 MB with it on (64 families); fails if the memo saves less than 4x.
- Verification (clean worktree at e8e86c5): `git apply --check patches/F12-001.patch` OK;
  `go test -count=1 -run 'TestF12Price|TestF12Scoped|TestDF24|TestDF27|Optimiz' -v .`
  expected all PASS; observed 20 PASS, 5 SKIP (opt-in scale/bench tests), 0 FAIL
  (raw/patch001/focused.log). Race run: 5 focused tests PASS under -race, no race reported
  (raw/patch001/focused_race.log).
- Limitations: (1) a chunk damaged after its price was memoized keeps its content price
  instead of falling back to the stored length; the price only weighs plan choice, rot is
  still found by reads, scrub and the DF24 rot tests (`TestDF24PlanCacheCannotHideRot` passes).
  (2) The memo is per open Store and lost on restart; the first pass after start still pays.
  (3) The residual slice cost is still O(store): manifest scan, authority record reload and
  the O(N x scopes) scope test remain (0.090 -> 0.325 s from 1024 to 4096 contents); the
  staged plan in the report addresses them. (4) Measured on synthetic text families only.

## F12-002: Close releases the remote client

- Scope: new `closeRemoteStore(root)` (LoadAndDelete, then close the disk cache and
  `CloseIdleConnections`), used by `Store.Close` and by `RemoteInit` when the config changes;
  `remoteDiskCache` gains a `closed` flag so no file is reopened after close; the loser of a
  `remoteStoreFor` race now also drops its idle connections.
- Before (clean worktree, test only, raw/patch002/before.log): FAIL, Close leaves the disk-cache
  file handles open until GC and the client connections up (6 handles and 5 connections in every open/close round).
- After (raw/patch002/after.log): PASS, 0 handles and 0 connections after Close in all 4 rounds.
- Verification (clean worktree at e8e86c5): `git apply --check patches/F12-002.patch` OK;
  `go test -count=1 -run TestF12CloseReleasesRemoteClient -v .` PASS;
  `go test -count=1 -run 'TestDF22|TestDF23|TestRemote' .` (36 tests) ok in 44 s
  (raw/patch002/focused_df22_df23.log).
- Limitations: a reader that calls `remoteStoreFor` after Close still recreates a client
  (unchanged from e8e86c5); a request running during Close finishes and bypasses the closed
  disk cache. The store still looks the client up by path; holding it on the Store is the
  larger change proposed in the plan.

## F12-004: bound the remote disk cache's open file handles

- Base: e8e86c5 with F12-002.patch applied.
- Scope: `remoteDiskCache` keeps an intrusive least-recently-used list of open handles and
  closes the oldest once `remoteDiskOpenFiles` (256, the pack handle default) are open; an
  entry keeps its slots and byte accounting while its handle is closed and reopens on next
  use. `file` now returns the handle it opened, so a concurrent close turns a read or write
  into a miss instead of touching a reused field. Byte eviction, forget and close go through
  `closeHandle`. No format or API change, no new environment variable.
- Before (raw/lifecycle/diskcache_handles*.log at e8e86c5; raw/patch004/before.log on
  e8e86c5 + F12-002): one page from each of 2,000 objects holds 2,000 handles (FAIL); 21,000
  objects exhaust a 20,000-handle limit and an unrelated open fails with "too many open files".
- After (raw/patch004/after.log): at most 256 handles; every page reads back intact through a
  reopened handle; byte accounting exact before and after forgetting half; 0 handles after
  close.
- Verification (clean worktree e8e86c5 + F12-002): `git apply --check patches/F12-004.patch` OK;
  `go test -count=1 -run 'TestF12RemoteDiskCacheHandleBound|TestF12CloseReleasesRemoteClient' -v .`
  PASS; `go test -count=1 -run 'TestDF22|TestDF23|TestRemote' .` ok in 46 s
  (raw/patch004/focused_df22_df23.log). Race run with F12-002: same set plus both F12 tests
  under -race ok in 449 s, no race reported (raw/patch004/focused_race.log).
- Limitations: reads that cycle across more than 256 objects pay one open per handle miss;
  the byte-eviction victim scan is still linear in cached objects (unchanged); not exercised
  against a real S3 remote or under production file limits.
