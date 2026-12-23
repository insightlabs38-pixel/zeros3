# DF112: eliminate duplicated exact Zstd SST analysis

Independent original comparison on DF135 6a8f18084021014b79f5b379c56c77554baa746e / engine 09f279f0e8ef237400e423185b922abaf96ff9e2. Owner advanced during the campaign to integrated DF139 8c8941471b643db3f833a6246fb3f0795041c396 / engine 93e4d6b121baf1c85a95bea369802a5ec3e09c7c. The actual SST encode function was identical between the two revisions. The final independent changes.patch is against pristine DF139 and has its own focused, race and compiled producer-identity verification; df135-tested.patch is the original paired measurement. No cumulative integration.

The Zstd data-block encode branch previously called native repSSDecodeBlock (which itself executes exact repSSanalyzeZstdBlock including verified replay), then repeated that same exact analysis to obtain the recipe. The candidate uses the single existing native analysis call that already returns both the exact decoded bytes and verified recipe. Existing original payload equality proof, block/decode size bounds, native checksums and final recipe validation all remain; no decode admission cap or replay promise changes.

## Actual producer and test

Use the official RocksDict 0.3.29 producer API ([package](https://pypi.org/project/rocksdict/0.3.29/), [documentation](https://rocksdict.github.io/RocksDict/rocksdict.html)), creating actual version-2 CRC32C SSTs in local owned scratch, then use RocksDB itself to ingest and read every original key/value before qualification. Public LogHub data and pinned historical ZeroS3 source form the row corpus. Four genuine Zstd tables (10/185/368/1,626 data blocks, 4KiB and 16KiB producer blocks) and independent Snappy/uncompressed controls. Each measured native arm produces both ordinary UKV and block-form exact recipe, checks native full SST bytes and selected original ranges through native replay with exact component identities. All twelve recipe/component/codec/layout identities match across four DF135 ABBA processes **and** both exact DF139 focused modes.

| Zstd table / form | Data blocks | Stock total Go allocation per analysis | Candidate | Reduction |
|---|---:|---:|---:|---:|
| small UKV | 10 | 86.14 MB | 47.05 MB | 45.4% |
| logs4k UKV | 185 | 1,450 MB | 730.05 MB | 49.7% |
| source16k UKV | 368 | 3,260.68 MB | 1,643.07 MB | 49.6% |
| source4k UKV | 1,626 | 19,187.62 MB | 12,800.80 MB | 33.3% |
| source4k block form | 1,626 | 12,797.08 MB | 6,410.26 MB | 49.9% |

These are cumulative allocation counters during one analysis, **not peak heap or RSS**. The UKV initial table inspection and native group handling still allocate; the exact duplicate block work is removed. Representative measured process CPU (two arms each) logs UKV 736→348ms, source16k UKV 2,138→1,600ms, source4k block form 5,162→3,048ms. Larger/form-specific timings have contention variation; no broad store throughput claim. The Snappy and uncompressed control allocations and all serialized identities remain essentially unchanged.

## Qualification

Final exact DF139 standalone owner compiled producer identity first passed before changing any source. Dry-run and real independent patch applied cleanly at the corresponding functions. Regenerated current source-map and producer identity via the exact DF139 identity test helper (new owner has extra cache kinds), compiled derived engine, focused both ordinary and outer-retire controls over all six SSTs with 12 native form rows each, and selected race qualification over small/185-block Zstd and Snappy; all exit 0. Outer-retire is a focused configuration control, not a claim to have run full authority lifecycle gates. No existing native assertion relaxed.

Accepted narrow but material native improvement. This removes redundant analysis work, not a change to the cost of exact Zstd range or whole replay after storage; retain existing admission limits until replay is separately measured. Source, owner-specific bookkeeping and reproducible producer/measurement receipts preserved. Test fixtures are generated from pinned LogHub/source bytes, native producer version and script, not a new engine dependency. Set ZEROS3_SST117_ROOT and run TestBacklogSST117 on the independently patched owner with Go 1.27. No cumulative work.
