# Reproducing F15

All numbers in this audit come from the files below. `W` is any scratch directory; nothing is written to the
repository's root. Go toolchain as in the repository's `go.mod`; Python 3 for the panel and controls.

## 1. Panel (public, digest-checked; not committed)
```
python3 -I code/fetch_panel.py $W/corpus            # writes $W/corpus/<family>/... and manifest.tsv
diff <(cut -f1-5 $W/corpus/manifest.tsv) <(cut -f1-5 raw/inputs_manifest.tsv)   # must match
python3 -m venv $W/venv && $W/venv/bin/pip install zstandard==0.23.0 brotli==1.1.0 pyppmd==1.1.1
```

## 2. Binaries (disposable detached worktrees)
```
git worktree add --detach $W/src e8e86c5
cp code/zeros3_f15_*_test.go $W/src/
cd $W/src
go build -o $W/bin/zeros3-e8e86c5 .                                          # base engine
go test -c -tags f15bench,df25bench,b6bench,b5locality,b1rangeexperiment -o $W/bin/p.test .   # lane stores
go test -c -tags f15bench -o $W/bin/prime.test .                            # prime / contract harness
go test -c -tags f15bench -o $W/bin/clib.test .                             # collection library codec
git worktree add --detach $W/apply e8e86c5 && cd $W/apply
git apply <audit>/patches/F15-cover-cold-dict.patch && go build -o $W/bin/zeros3-applied .   # patch v3
git apply <audit>/patches/F15-X-big-native-dict.patch && go build -o $W/bin/zeros3-big .     # prototype
```
Check binary hashes against `raw/holdout_binaries.txt` and `raw/big_binary.txt` (same toolchain needed for
byte equality).

## 3. Engine stores and cold moves
```
W=$W code/run_lanes.sh                       # fx/<family>/{cdc,def-archive} through the engine write path
W=$W Z=$W/bin/zeros3-e8e86c5 OUT=$W/cold_base  code/run_cold.sh   # raw/cold_base_timed.txt, holdout_cold_base.txt
W=$W Z=$W/bin/zeros3-applied OUT=$W/cold_patch code/run_cold.sh   # raw/cold_patch.txt, holdout_cold_patch.txt
W=$W Z=$W/bin/zeros3-big     OUT=$W/cold_big   code/run_cold.sh   # raw/cold_big.txt
```
Each line reports `cold_alloc`, `verify` and rebalance seconds; cold pack bytes are
`find <store>/tiers/cold/packs -type f -printf '%s\n'` summed (`raw/patch_*_bytes.tsv`, `raw/big_bytes.tsv`).
Holdout families: `FAMS="npmB jsonB binB can-json rollup-node"` (only after reading HOLDOUT.md). Old-binary
reads: `zeros3-e8e86c5 verify -store <patched store> -deep` (patch v3: ok; prototype: fails, see
`raw/big_oldbinary_verify.txt`). Patch tests: in `$W/apply`, `go test -run 'TestDF23|Dict|Native|Cold|Rebalance|Tier|Recompress|Repack' .`;
prototype tests: in `$W/big`, `go test -run 'TestF15|TestDF23' .`. `code/cold_repack.sh` is the DF25 repack
method kept for comparison (F15-011).

Decode CPU (F15-012): build `zeros3-pool0` from e8e86c5 + `patches/F15-dict-window-pool.patch`, then time
`verify -store <store> -deep` five times per binary and store with bash `time` (user + sys), as recorded in
`raw/decode_timing_pool0.txt` (current format) and `raw/decode_timing_pool.txt` (prototype stores, binary from all
three patches). The pool patch's test: `go test -run TestF15DictWindowPool .` (also with `-race`).

## 4. Research contracts
```
W=$W code/run_prime.sh                                         # raw/prime.jsonl (dev modes)
W=$W M=anchor:1048576 FAMS="jsonA npmA binA" OUT=$W/raw/prime_anchor.jsonl code/run_prime.sh
W=$W M=group:1048576:cover FAMS="npmB jsonB binB can-json rollup-node" OUT=$W/raw/prime_holdout.jsonl code/run_prime.sh
code/run_clib.sh $W/bin/clib.test $W/corpus $W/clib $W/raw/clib.jsonl            # dev CLIB battery
code/run_clib_holdout.sh $W/bin/clib.test $W/corpus $W/clib $W/raw/clib_holdout.jsonl   # frozen candidates 2, 3
```
Mode strings (`code/zeros3_f15_prime_test.go`): `none`, `pack` (engine's legacy sample), `cover:B:K:D`,
`coverS`, `coverP` (patch selection), `obj`, `solid`, `group:G[:cover]`, `anchor:B`, `hybridP`. CLIB variables:
`F15_LIB` (library bytes), `F15_TRAIN` / `F15_CODE` (`all`, `odd`, `even`, `q1`-`q4`, `upto3`).
Per-pack metadata (`raw/meta.jsonl`): `F15_PACKS=<store>/tiers/cold/packs F15_ENTRIES=1 prime.test -test.run TestF15PackStats`.

## 5. External controls and tables
```
$W/venv/bin/python -I code/controls.py $W/corpus $W/raw/controls.jsonl jsonA,npmA,binA
$W/venv/bin/python -I code/controls.py $W/corpus $W/raw/controls.jsonl ts-js,esb-elf obj,blk64,cond,solid
F15_DIR=$W/clib/npmA-32768-all-all $W/bin/clib.test -test.run TestF15ClibDumpLib     # writes lib.raw
$W/venv/bin/python -I code/controls_ppmd.py $W/corpus npmA $W/clib/npmA-32768-all-all/lib.raw  # raw/ppmd_prime.jsonl
$W/venv/bin/python -I code/controls.py $W/corpus $W/raw/controls.jsonl bert obj,blk64,solid   # 126 rows in all
python3 -I code/headroom.py raw                                # raw/headroom.tsv and the DECISIONS.md table
```

## Code manifest
| file | role |
|---|---|
| `code/fetch_panel.py` | panel fetch with registry digest checks |
| `code/zeros3_f15_lanes_test.go` | TestF15Build / TestF15Lanes wrappers over the B6 lane harness |
| `code/zeros3_f15_prime_test.go` | LZRC research contracts (engine coder in-process, every block decoded) |
| `code/zeros3_f15_clib_test.go` | standalone collection library codec, fresh-process decode, damage refusal |
| `code/zeros3_f15_packstats_test.go` | per-pack and per-entry cold metadata dump |
| `code/cold_rebalance.sh`, `code/cold_repack.sh` | production cold move; DF25 repack method |
| `code/run_*.sh` | batteries above |
| `code/controls.py`, `code/controls_ppmd.py` | external coder controls |
| `code/headroom.py` | headroom table from raw/ |
| `patches/*.patch` | engine patch v3 and the prototype (incremental), see patches/README.md |
