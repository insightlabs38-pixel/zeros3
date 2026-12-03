# DF29 method

**Host.** One Linux VM: 4 vCPU Intel Xeon @ 2.10 GHz, 15 GiB, ext4 root. Go 1.27.0 (go.mod). Timing runs
did not overlap other jobs; the host is shared and noisy (+-15% between identical runs), so codec speeds
are best-of-N over alternated A/B binaries and lanes report process CPU, not wall.

**Codec panel** (`TestDF29CodecPanel`, `ab.sh`). DF23 corpus (`../DF23/corpus.tsv`, `fetch.py` with
SHA-256 checks), dev and val sets; first 1 or 4 MiB per object, 64 KiB restartable blocks, no dictionary,
the order-0 screen as in the engine. Each run records stored bytes, encode and decode MB/s and a digest
of every stream. An encoder change counts as byte-identical only when every digest matches. Control: the
DF28 close engine. liblzma 5.x (`xz --format=raw --lzma1=preset=6,lc=3,lp=0,pb=2,dict=64KiB`) is the
external reference at the same settings on the same host.

**Delta-frame lanes** (`zeros3_df29_bench_test.go`, `lanes.sh`). DF25's families, fixtures and harness
unchanged (`../DF25/make_inputs.py`, `panel.sha256`). Each family's versions are PUT under one key into a
CDC store; each lane optimizes a copy (default policy, profile mixed or archive, Apply), then gc, repack,
compact and deep verify. Lane `d25-*`: the engine with `noLZRCFrames` (the DF25-DF28 default, DEFLATE
frames). Lane `def-*`: the candidate. `../DF25/cold.sh` then moves every pack to the cold tier, recodes it
(LZRC 64 KiB records) and verifies. Storage = `st_blocks*512` of every store file except the disposable
`plan-cache/`. CPU = process CPU of the optimize call.

**Reads.** Replay panel (`TestDF29ReplayPanel`): every delta version of a lane store replayed whole from a
fresh authority context (no frame or body cache), 7 reads per mode, median, with block-decode helpers free
and with all helpers taken (serial). Signed panel (`TestDF29Signed`, DF25's `TestDF25Signed` with 4x the
samples): SigV4 GETs through `NewServer`, page cache dropped and read caches purged before every read, lanes
in rotating order; it reads each family's current version only.

**Block decode panel** (`TestDF29BlockDecodePanel`): 256 KiB LZRC records (the CDC maximum chunk), decode
latency and process CPU per wall second with helpers free versus none free.

**Rules.** `FROZEN.md` (committed before any holdout family was built; two dev-only revisions recorded
there with their reasons). Holdout: caniuse JSON / .tgz / SQLite and sed tar / .tar.xz. BusyBox (DF25
holdout) is NOT RUN: busybox.net resets connections from this host.
