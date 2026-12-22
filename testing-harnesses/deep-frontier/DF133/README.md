# DF133: declared sources, a native representation for producer-described deterministic data
Baseline research/next 7d140c33 (DF128-DF131), engine ed6336f9. Candidate engine blob e1220751. New representation kind 20, store feature
`source1`, `POST /_zeros3/v1/source`, `zeros3 source put|adopt`. Ordinary PUT, GET and the optimizer decide as before.

## What it is
A producer that knows how its bytes arise sends a typed description and the SHA-256 of its own output. The server generates the object
through the stored representation, and publishes only if that digest comes out. The object is what an upload would be: same ETag, chunk list,
versions, preconditions. `put` creates it without an upload; `adopt` changes only the stored form of an object already there. Nothing scans or
guesses: opaque data stays opaque, and the only entry is this explicit call.

A recipe (`ZS3G` v1) is a list of up to 1024 segments, data and not code:
- **literal**: headers, CRCs, last elements (64 KiB in all). It makes real files (.npy, .npz, VTK, dumps) describable, not only bare streams.
- **table**: fixed rows with affine integer or IEEE columns `start + step*((i/repeat) mod cycle)`: arange, linspace, meshgrids, index and label
  tables, constants and patterns in one rule. Every operation is rounded; no fused multiply-add.
- **random**: seekable public generators from their complete state: PCG64, PCG64DXSM, Philox4x64 (NumPy), PCG (Go), SplitMix64 (Java) and
  MT19937 (Python, NumPy legacy); raw words or the standard 53/24-bit uniforms.

Every segment starts at any offset in constant time. A probe digest over both ends of the first 16 generated segments stops a build that would generate
other bytes before it serves a range. GC and reachability never run a generator.

## Decisions against F42
| F42/F43 | here, and why |
|---|---|
| ten operations | three; constant, period, ramp and record are one table rule. Philox4x32 dropped: no producer here to check it against |
| seeds and seeding rules | the generator's state only, which producers can read; no seeding rule in the format |
| MT19937: linear seek, checkpoints "cost more than they save" | kept. That was 64 KiB spacing on a sparse object. At 512 KiB the states are 0.48% of the output and a 4 KiB range takes 0.6 ms |
| adopt after upload | also create without upload, one proof pass that yields digest, chunk list and MD5 |
| break-even 64 KiB | about 5 KiB: grouped records and packs leave 0.9 KB per object (raw/small.txt) |
| kind 19, `gensrc-v1` | kind 20: 19 holds another recipe in F42's lab stores |
Rejected: normals, bounded integers and other rejection samplers (no fixed position per element); ChaCha8 and ciphers (the description is a key);
big-endian generator output (no producer found); automatic recognition (F42's negative stands).

## Results (4 vCPU, one host; every byte compared; raw/)
Storage, allocated bytes after gc, compact and repack -recompress:

| | logical | chunks, compressed | + archive optimizer | declared |
|---|---|---|---|---|
| development, 27 objects | 343.5 MB | 215.2 MB | 219.3 MB | **0.57 MB** |
| held-out, 11 objects | 93.4 MB | 59.7 MB | 61.4 MB | **0.21 MB** |
| two 1 GiB objects (PCG64, MT19937; no maintenance run) | 2147 MB | 2151 MB | - | **6.3 MB** |

What is left is mostly MT19937 states (0.3 of 0.57 MB) and manifests (0.15 MB).

Reads over HTTP, median, geometric mean of source/chunks over objects (A/A arm 0.84-1.06):

| | dev, seekable (22) | dev, MT19937 (5) | held-out, seekable (9) | held-out, MT19937 (2) |
|---|---|---|---|---|
| 4 KiB range | **0.47** | 1.43 | **0.62** | 1.83 |
| 1 MiB range | **0.61** | 0.99 | **0.69** | 1.31 |
| whole | 0.94 | 1.20 | 1.04 | 1.20 |

- Server CPU, source against chunks: 4 KiB ranges 0.69-0.77x, 1 MiB 1.04-1.13x, **whole 1.34-1.41x**.
- **1 GiB whole: 1.97 s against 1.09 s (PCG64), CPU 2.4x** (raw/big.txt; the MT19937 chunk arm was too noisy to compare). One sequential SHA-256 of the object bounds it near 1 GB/s.
- Requests per second at 1, 4 and 16 clients, 4 KiB: +29, +9, +9% on development, +22, -3, **-21%** on held-out (A/A there -11 to -6%). Whole
  objects at 1 and 4 clients: +14, -12% and +25, -5%. Peak RSS 24-54 MB against 51-253 MB.
- Create: 27 objects in 1.0 s with one client process each; uploading them took 0.95 s and 341 MB. 1 GiB: 1.9 s, 29 MB RSS.
- Long reads of all codecs now recycle their piece buffers and sources generate in place: source reads 828 to 1039 MB/s in process, CPU -24%
  (dev, before/after). A gzip object read whole: 2050 ms against 2012-2070.

Held-out (code/heldout.py, fixed by hash before its first run: C, Go, node, Java, CPython and NumPy producers, .npz, VTK): 11 of 11 exact and stored
as sources. Eight controls, 16 claims: normals, bounded integers, urandom, gzip, ELF, a sine, one element off by one ulp, and a C grid compiled with
fused multiply-add. None changed an object. **One found a defect**: adopting an unprofitable wrong description (zeros for an ELF file) answered
200 "ordinary" without checking the claim. Fixed after the freeze: such a claim is now checked and refused (held.controls.frozen.txt, held.controls.txt).

Exactness: producers' own files as oracle, Random123 vectors, the C++ standard's MT19937 value, Go's own PCG. The same 27 files are exact under 386
soft-float and wasm; arm64, ppc64le, s390x, riscv64 and loong64 were only disassembled (no fused operation), not run.

## Life cycle (raw/held.lifecycle.txt, zeros3_df133_test.go)
Reopen, deep verify, gc, optimize (keeps sources), delete, revert, crash points, races of equal declarations. Closure replication moves 0.21 MB; to a peer
without `source1`, by chunks or by bundle the generated bytes travel and arrive as ordinary content. Managed remote backup and restore keep the
source. The baseline binary refuses the store at open. Damaged states fail reads and verify.

## Limits
- Useful only to producers that describe their data; how much real data that covers is unmeasured. The fixtures are generated, on one host.
- A range has no digest of its own (as for other representations): it rests on the recipe's address and the probe.
- Recipes are readable in the store: no secret seeds. A C or Fortran producer built with fused multiply-add is refused, not approximated.
- Revert and bundles expand. At most two declarations generate at once; later ones wait. A refused MT19937 claim leaves its states for gc.

## For DF135 and DF136
- Reserved: kind 20, feature `source1`, `ZS3G` v1, section 18. DF132 (`packref1`) and DF135 (`packstatic`) both claimed **pack codec 8** at 15:10 UTC.
- `Store.declareSource(ctx, spec, sha, adopt=true)` publishes a proved body record without needing an object: a detached base. Any reader gets it
  through `authRepBody` by range (`source()`: never materialized). The planner already builds deltas over sources and keeps the base alive
  (TestDF133SourceAsBase: an edited version costs under 64 KB), so DF136 needs neither a residual codec nor a second envelope.
- Shared code touched: `repSeekRead` (piece pool), `ingestOptions.sink`, `publishSyncManifest` split into `commitSyncManifest`, `srcmap.py` (one row).

## Tests and commands
Neighbouring suites (raw/suites.txt): normal 589 pass, 17 skip; retire-all 479 pass, 6 skip; 0 fail; race clean. They ran before the digest fix (normal also
before one flag became atomic); all DF133 tests passed again in both modes on the final code. Fuzz 30 s, 210k inputs. No blanket gate was run.
`oracle.py OUT 8 7`, `heldout.py OUT`, then `arms.sh CORPUS STORES`, `reads.sh CORPUS STORES OUT`, `controls.sh`, `lifecycle.sh`, `big.sh`, `sum.py`; they expect
bin/base, bin/new and bench/ (bench.go.txt) side by side. perf-book sections 8.3, 9.1 and 9.4 read: 8.3 led to the piece pool; breaking the generators'
dependency chains was not worth it with hashing at 35% of the CPU and generation at 30%.
