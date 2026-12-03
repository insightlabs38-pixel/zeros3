# DF25 method

**Host:** one Linux VM (4 vCPU, 15 GiB, ext4), Go 1.27.0, engine built from this branch. Measurements ran one
at a time on an idle host. CPU is process CPU of the optimize call. Allocation is `st_blocks * 512` of every
store file except the disposable `plan-cache/`, which is reported separately.

**Panel** (`make_inputs.py`, hashes in `panel.sha256`):
- *Authentic, decoded:* TypeScript `typescript.js`, GNU grep and sed tars, mime-db and caniuse JSON (DF20
  fixtures, `../DF20/fetch.py`).
- *Authentic wires:* the same releases as published `.tgz` / `.tar.xz` / `.tar.gz`.
- *Executables:* mikefarah/yq 4.44.1/2/3/5 linux-amd64 (Go); busybox 1.31.0 and 1.35.0 musl x86-64 (C, two builds
  from busybox.net).
- *Producer-regenerated:* SQLite histories. Version i is a copy of version i−1 with the authentic JSON release i
  applied as row upserts and deletes (mime-db: 0.5 MB, caniuse: 40–44 MB).
- *Controls:* three 4 MiB random files (seed 25).
- *Split:* dev = TypeScript, grep, mime (JSON, .tgz, SQLite), yq, random. Holdout = caniuse (JSON, .tgz, SQLite),
  sed (tar, .tar.xz), busybox. Holdout stores were built and measured once, after `FROZEN.md` was committed
  (`de5a335`). The engine candidate did not change afterwards.

**Lanes** (B6 harness, `zeros3_df25_bench_test.go`). Each family's versions are PUT under one key into a CDC
store. Each lane optimizes a copy (`AuthorityOptimize`, Apply, default policy and the named profile), then gc,
repack and compact, then deep verify.
- `ex-*`: exact copies only (`noResidual`), the incumbent.
- `def-*`: the engine default (residual copies).
- `st-archive`: default plus every structural kind (`AllowRep`, `Canonical`, `Splice`, `Executables`).

`cold.sh` then moves every pack to the cold tier and recodes it (`repack -tier cold -recompress -record-blocks
64`, DF23 LZRC) and verifies again. The cold allocation is the storage metric.

**Oracle** (`oracle.py`): xz `-9e` with a 192 MiB dictionary over the decoded concatenation of a family's versions
(long-range delta plus strong entropy coding). It is a reference bound, not a recipe-charged representation.

**Screen** (`zeros3_df25_screen_test.go`): before any engine change, the same matcher and framing were run with
literal gaps recoded as residual copies (inline, XOR, split streams), to measure headroom per family.

**Reads** (`TestDF25Signed`): SigV4-signed GETs through `NewServer` on each archive lane's store. The current
object is a delta at depth 1–2. Page cache is dropped and in-process caches are emptied before every read, and
lanes run in rotating order: 24 × 4 KiB, 12 × 64 KiB, 6 × 1 MiB, 3 × whole per family and lane. Every response is
compared with the original bytes. The sample counts are small, so differences under about 20% are noise.

**Not measured:** real cloud, remote cold tier (DF22/DF23 paths are unchanged by this batch), real media, power
loss, model-weight histories (none small and authentic enough to fetch), Parquet/SST (covered by B10).
