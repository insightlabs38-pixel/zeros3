# F25B addendum: Go 1.27 build and older-build compatibility (F25BX)

Verdict: **F25B's COMPLETE holds, and the one check it owed now passes.** Builds that predate ZMF3 refuse a store that
holds ZMF3 manifests and leave it byte for byte unchanged. With the real Go 1.27 toolchain, the 17 tests that failed in
F25B's final suite all pass, and the full suite has no failures on any tree: P1+P2, P1, P2 and the unchanged engine.

Pin: engine DF58 close da792220 (zeros3.go sha256 89cf5738). Patches as published in patches/ (P1 sha256 3eb4962f,
P2 01057ea8). F25B's own files are unchanged; this addendum adds `F25BX_GO127_ADDENDUM.md`, `code/f25bx_*`,
`code/zeros3_f25bx_compat_test.go.txt` and `raw/f25bx/`. research/next, main and audit/dot are untouched.

## Toolchain (raw/f25bx/toolchain.txt)
- Go 1.27.5 linux/amd64, the current patch of the version go.mod names (`go 1.27.0`).
- The go.dev archive host was refused by this host's network (HTTP 403), so the toolchain came through Go's own
  toolchain download (`GOTOOLCHAIN=go1.27.5`, module golang.org/toolchain v0.0.1-go1.27.5.linux-amd64 from
  proxy.golang.org). Its hash h1:sPYjVmg/… matches sum.golang.org.
- No uuid stand-in and no go.mod edit this time. Env: `GOTOOLCHAIN=local GOPROXY=off CGO_ENABLED=0` (code/f25bx_env127.sh).
- Trees: unchanged engine, P1 alone, P2 alone, and P1+P2. For P1+P2, P2 was applied with `--reject` over P1 (the one
  rejected hunk is the `rgProducerSource` line), then `ZEROS3_PRODUCER_UPDATE=1 go test -run '^TestDF45ProducerIdentity$'`
  regenerated it; TestDF45 then passes. zeros3.go sha256: engine 89cf5738, P1 c7cfe8ce, P2 a8ae1742, P1+P2 8b57d795.
  `go vet` is clean on all four.

## The 17 tests from F25B's final suite (raw/f25bx/t17_*.log, code/f25bx_t17.sh)
All 17 pass on every tree: unchanged engine 88.3 s (it built the old engines), P1 23.4 s, P2 23.1 s, P1+P2 23.3 s.
- The 11 that build an older engine now build it: 9 historical commits (dfbbc8b9, 1e261c29, b1d5e555, a87a40f2,
  e4958a4f, 68b25937, 89cf2f4a, b2cde270, d0391eb2), each with go1.27.5.
- The 6 that F25B saw fail the same way on the clean baseline (TestAuthorityClosureSyncReplication, TestB10IncumbentNoWorse,
  TestDF2CompactBasis, TestDF2CompactAuthorityEdges, TestFB02_PeerResponsesAreBounded, TestGF7TranslatedAuthority) also
  pass, on the unchanged engine as well. The engine is the same and only the toolchain changed, so they came from
  building with go1.25.1 plus the uuid stand-in, not from the engine or the patches. "Unchanged" in F25B's sense still holds, because the patches change none of them.

## Full suite with go1.27.5 (raw/f25bx/full_*.log, code/f25bx_full.sh)
`go test -count=1 -timeout 150m .` in each tree, one after another:

| Tree | Result | Time |
|---|---|---|
| P1+P2 | ok, no failures (F25B with go1.25.1: 17) | 1911.8 s |
| Unchanged engine | ok, no failures | 1780.4 s |
| P2 alone | ok, no failures | 1768.0 s |
| P1 alone | ok, no failures (F25B with go1.25.1: 20, 3 of them the stale DF45 table it then fixed) | 1763.7 s |

The P1+P2 suite ran while the compatibility tests below ran on the same 4 vCPUs; it still passed.

## Do older builds refuse a ZMF3 store? (code/zeros3_f25bx_compat_test.go.txt)
TestF25BXOldBuildsRefuseZMF3Store builds 12 older engines and runs every store command on three ZMF3 stores written by
the code under test. Each store's tree digest is taken before and after every command, and the store is restored
from a pristine copy if anything changed. Results per row: raw/f25bx/old_builds_p2.jsonl and old_builds_p12.jsonl.
- Builds, newest first: DF58 da792220, DF57 6b7c494c, DF52 804fa8ab, DF51 e4958a4f, DF39 a87a40f2, DF29 89cf2f4a,
  B8 1e261c29, ZW2-B1 b2cde270, T1 d0391eb2, Z4-C1 b1d5e555, Z4-P7 dfbbc8b9, Z4-P3 68b25937.
- Stores (format 11): `mixed` (30 ZMF2 then 30 ZMF3 objects, a copy, an unlisted content type, a snapshot), `zmf3`
  (ZMF3 from the first object, with a snapshot) and `packed` (mixed, compacted and repacked into format 2 packs).
- 42 commands: stats, verify (-deep), doctor (-deep, -retire-bad-representations, -repair-pack-dictionaries), gc (-apply),
  compact (-dry-run), repack (-apply), scrub, tier status/rebalance -apply/move -all -apply, versions, restore,
  locator-build (-ordinals), namespace-checkpoint (-pages), namespace-pages, snapshot-pages-gc -apply, legacy-copy,
  journal inspect/cursor/seal (-upgrade)/unseal/salvage (two cuts), bundle export, pack-parity create, authority
  status/features/revert -all -apply, remote status, `serve` and the bare server form (6 s deadline: still running
  would mean it serves).

Result, P2 and P1+P2 alike (1,512 rows each, 0 unexplained changes, test PASS):
- **DF58, the build these patches apply to, refuses every store-opening command on every store (37 commands × 3
  stores = 111 runs) with `the store requires the "manifestbin3" feature`.** It knows every other feature these stores carry, so the refusal is the ZMF3 fence alone.
  The control (TestF25BXControlZMF2StoreOpensInDF58): DF58 opens and deep-verifies the same fixture written as ZMF2.
- DF57 and DF52 name the same fence. DF51 back to Z4-C1 refuse on `packhdr2`, which DF52 introduced. Z4-P7 and Z4-P3
  predate the feature list and stop at `journal replay failed` on the first binary record. Commands a build does not
  have end in a usage error. No build served the store, and no store-opening command exited 0 or changed a byte.
- Offline journal and pack tools, the one exception: `journal inspect`, `journal unseal`, `journal salvage` and
  `pack-parity create` work below FORMAT.json's features and never read a manifest, so DF58 down to DF29 run them on a
  ZMF3 store. They behave exactly as they do on a ZMF2 store (raw/f25bx/offline_tools_df58.txt):
  - unseal rewrites FORMAT.json without `journal_seal`, and keeps `manifestbin3` in the feature list;
  - salvage at the journal's end keeps every frame. Salvage at the last frame drops that frame, as its
    `-i-understand-data-loss` flag says, and keeps the original in journal/quarantine;
  - afterwards the old build still refuses the store, and the ZMF3 build reads every remaining body exactly and
    passes verify -deep.

  This is pre-existing behaviour of those tools, not a gap in the ZMF3 fence. Worth knowing: an older build's
  `journal unseal` rewrites FORMAT.json with its own field list, so a future change that adds a FORMAT.json field
  (rather than a feature name) would lose that field to an older unseal.

## Bundles and replication from a ZMF3 store
- Bundle (TestF25BXBundleToOldBuilds, raw/f25bx/bundle_*.jsonl): the bundle exported from a ZMF3 store carries the 7
  manifests as ZMF3. All 12 older builds parse it with `bundle inspect`. All 12 refuse `bundle import` with
  `manifest … is malformed: invalid character 'Z'`, into a fresh store and (where the build can open it) into an
  existing ZMF2 store, which stays byte for byte unchanged and passes that build's verify -deep. So a ZMF3 bundle
  fails closed in an older build. It cannot be imported there, which matches F25B's note that bundle import raises
  manifestbin3.
- Replication (TestF25BXReplicateToOldDestination, raw/f25bx/replicate_*.jsonl): the ZMF3 store, served by the
  code under test, replicated all 7 objects into DF58, DF57, DF52 and DF51 servers with exact bytes; each destination
  passes its own verify -deep and does not carry manifestbin3. Manifests do not cross the wire.

## What this does not cover
- No way back: once a store has manifestbin3 there is no command that rewrites its manifests as ZMF2 and lowers the
  fence (clearNativeJournalMarkers refuses, by design). Rolling back to DF58 means restoring from a copy or
  re-ingesting. This is the same for manifestbin today.
- Builds older than Z4-P3 (2026-11-10) were not built; they already fail on ZMF2 stores.
- The F25B fuzz targets were not rerun under go1.27.5; the unit tests ran in the full suites.

## Reproduce
```
. code/f25bx_env127.sh            # GOROOT = the go1.27.5 toolchain; GOTOOLCHAIN=local GOPROXY=off
code/f25bx_t17.sh <tree>          # the 17 tests; trees: engine, P1, P2, P1+P2 applied to da792220
code/f25bx_full.sh <tree>...      # full suites
cp code/zeros3_f25bx_compat_test.go.txt zeros3_f25bx_compat_test.go   # in a tree with P2 (or P1+P2)
F25BX_OUT=out go test -count=1 -v -run 'TestF25BX' .
F25BX_KEEP=keep go test -run TestF25BXKeepStores . && code/f25bx_offline_tools.sh keep <DF58 binary> <P2 binary>
```
