# DF23 method

## Environments and what they are

* **Host:** one Linux VM, 4 vCPUs, 15 GiB RAM, ext4, Go 1.27.0. CPU numbers are
  single-host and include the in-process endpoint and network proxy where a
  network is involved.
* **Remote endpoint:** an in-process ZeroS3 server acting as a generic
  S3-compatible endpoint, behind DF22's network simulator (`df22Net`: one RTT
  per request, a shared token bucket per direction). Results are **simulated
  WAN measurements on a local endpoint, not real-cloud validation** (NOT RUN).
* **Reference codecs** (zlib, xz/LZMA, zstd, Brotli, LZ4 through Python
  bindings) are measurement controls only; none is a runtime dependency.

## Corpora

* **DF23 codec corpus** (`corpus.tsv`, `fetch.py`, SHA-256 pinned): 26 authentic
  objects in six categories (source/package, binary/executable,
  database/Parquet, logs/JSON, model checkpoints, high-entropy controls), split
  into dev (development), val (validation) and confirm (untouched until the
  final confirmation). Logs/JSON larger than 24 MiB are the first 24 MiB of a
  GH Archive hour, cut at a line boundary (streamed, recorded in `how`).
* **DF20 histories** (`../DF20/fixtures.tsv`): versioned TypeScript, grep,
  mime-db (dev) and caniuse, sed (holdout), for every end-to-end cold-path
  measurement, so DF22's conditions carry over.

## Codec measurements (`zeros3_df23_bench_test.go`)

Objects are cut by the engine's CDC v1. Each chunk is one record; a record is
coded whole (`block 0`) or as independent blocks of 16/32/64 KiB. Every block
that does not shrink is stored raw, and the record must save 1/16 of its
logical size **including its block table** (36 B header + 36 B per block), or
it is stored raw: the engine's rule. DEFLATE is the engine's own writer
(level 6). Encode and decode are single-threaded wall time on an idle machine.

The dictionary experiment groups chunks into 32 MiB packs in arrival order and
trains each pack's dictionary from its own records with the B5 sampler. It
charges **both** stored dictionary copies: codec 2 stores two raw copies;
LZRC stores its dictionary LZRC-coded, twice.

The entropy attribution instruments the encoder: each chosen operation is
charged its price under the model at coding time (1/16-bit resolution). The
semi-static comparisons code the same literal sequence with an order-0 or an
order-1 (3-bit previous-byte context, as LZRC) empirical-entropy code per 64
KiB block, charging 4 bits per present symbol plus 8 bits of header per table.
These are empirical entropies of the realised parse, not formal lower bounds.

## End-to-end cold path (`zeros3_df23_cold_linux_test.go`)

For each encoding the fixture PUTs the DF20 history (manifests as files,
small objects' chunks packed raw), moves everything to the cold tier, recodes
with `repack -tier cold` (none for `raw*`), offloads through the simulator and
reads with a fresh store (cold memory cache) per operation: whole objects,
100 random 4/16/64 KiB and 1 MiB ranges, and 8-at-a-time nearby 4 KiB ranges.
Local cold reads run before offload. `raw-noindex` reproduces DF22's stubs.

Read-ahead compares DF22's fixed operating point (`default`), DF22's naive
control and the adaptive policy on raw DF22 fixtures. The policy was tuned on
the dev histories over three iterations (receipts keep every iteration as
`adaptive-v1..v3`), then frozen and run once on the holdout histories.

The disk-cache benchmark runs one workload twice (Zipf 64 KiB ranges plus three
whole objects) with a simulated restart between the passes, under no cache,
the memory cache, and memory plus disk cache.

## Limits

No real cloud, packet loss, jitter or TLS handshakes. Process exits are
simulated by `os.Exit` at named hook points, not power loss. The concurrency
benchmark runs every client in one process.
