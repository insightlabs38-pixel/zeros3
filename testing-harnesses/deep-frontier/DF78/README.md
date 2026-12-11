# DF78 · Multipart reconstruction and assembly

**Baseline:** `research/next` df6dafb73 (DF75_DF76_INTEGRATED). Host: 4 vCPU Xeon (SHA-NI), Go 1.27.0, no PMU: process CPU per op, wall, B/op, pprof. Literature: AWS multipart overview and integrity guide (full-object checksums are linearisable CRCs only; SHA/MD5 are not composable), FastCDC (Xia et al., ATC'16: Gear window = mask bits, cut-point skipping delays resynchronisation), SEDA (bounded queues, backpressure, degrade instead of queueing). Book: ch. 9 (dependency chains), ch. 13 (task granularity, coherence), §8 (buffers), §2.6–2.7 (A/A, interleaving).

## Incumbent cost map
Completion re-ingested the concatenation: the request goroutine read every part chunk and verified its SHA-256, copied it into a pipeline batch and CDC-scanned it; a worker computed the object SHA-256 (D60-P: the reader was the critical path, ~0.6 GB/s). UploadPart also computed a whole-part SHA-256 that is recorded nowhere unless a claim or the research frontier needs it. The research proof (multipartadopt, J2 only) needs every seam to fall on a natural cut, which is ~1/64 KiB likely; in practice it served single-part uploads.

## Changes (zeros3.go §11b, ingest options in §4)
- **Seam-aware assembly (`assembleMultipart`).** A CDC v1 cut decision depends only on bytes since the chunk start (`cdcCut`), so when the canonical scanner has just cut at a part chunk's start, it cuts at that chunk's end iff the part's chunker did (every chunk but a part's last). Such chunks are adopted (verified by their read, presence-pinned) without scanning; only each part's last chunk until the scanner next cuts on a part chunk boundary is scanned, hashed and staged. No stored proof, no format change; the sink policy is ingest's. Part chunk reads+verification run on two persistent workers with an 8-chunk ordered ring (≤2 MiB), admitted by the ingest pipe slots; without a slot (saturation) reads run inline.
- **Background prefix digest (`mpPrefix`).** As parts commit, a bounded background extension (GOMAXPROCS/2 slots, per-chunk op entry, stopped by Close) reads and verifies parts 1,2,… in order and keeps the SHA-256 state after each. A completion holds it, waits for the part in flight, and uses the state after the longest leading run of *the exact part records* it selected; those parts' chunks are then only presence-checked unless the seam scan needs their bytes. Replacing part j cuts the chain back to j−1. Memory only (a SHA state holds unhashed tail bytes); a restart falls back to full assembly. Disabled when the research tap chains inline.
- **UploadPart / UploadPartCopy ingest.** `ingestOptions.noObject` skips the part's whole SHA-256 when nothing needs it (no signed fixed hash, no SHA-256 claim, no research tap). Copied parts pass their exact range length (D60-U), taking the pipeline/direct-pack route like an UploadPart of that size.

## Evidence (raw/ab-*.txt: 3 interleaved rounds vs the baseline binary; A/A in raw/aa-complete.txt within ±11%)
| Lane | wall | CPU |
|---|---|---|
| Complete only, prefix caught up (parts uploaded first): 2 / 8 / 32 parts | 0.48–0.59 / 0.18–0.19 / 0.09–0.13 | 0.45–0.52 / 0.14–0.15 / 0.07–0.11 |
| Complete only, no prefix (restart): 2 / 8 / 32 parts | 0.54–0.61 | 0.81–0.88 |
| Complete, page cache evicted, 8 parts (prefix / none) | 0.20 / 0.52 | 0.16 / 0.82 |
| Concurrent completions 2/4/8 clients, no prefix | 0.83 / 0.92 / 0.97 | 0.89–0.93 |
| HTTP lifecycle 8 parts (UploadPart×8 + Complete), unsigned, conc 1/4 | 0.62 / 0.67–0.69 | 0.81–0.83 |
| same, signed payload (part SHA still required) | 0.69–0.81 | 0.91–0.99 |
| HTTP lifecycle 2 parts | 0.75–0.99 | 0.80–0.98 |
| UploadPartCopy 64 MiB ×1 / 8 misaligned ranges + Complete | 0.72–0.74 / 0.51–0.63 | 0.82–0.89 |
- Floor: without a prefix, completion is the object SHA-256 chain on one core (raw/profile-complete.txt: SHA ≈ 0.8 ns/B here, CDC 0.4% of samples); W=1 worker was 15–20% slower, W=3 no faster. With a prefix it is O(seams) reads plus one presence check per chunk.
- Seams (TestDF78SeamStats, 8 trials × 7 seams): random data rescans 1.41 chunks/seam (1.7% of bytes); low-entropy text 4.4 chunks; all-zero data never resynchronises (max-length cuts keep a different phase) and is scanned in full, as before.
- Physical result (TestDF78PhysicalParity): identical chunk set and stored bytes to the incumbent re-ingest.

## Correctness
`TestDF78AssemblyCanonical` (ordinary ingest of the concatenation as oracle; random, on-cut, max-stride and single-part seams, repeated and edited parts; workers / inline / no prefix), `TestDF78Prefix` (seam-only reads, replaced part, subset and leading-subset selections, abort, Close during extension, reopen), `TestDF78PrefixRaces` (replacement × two completions × abort, -race), `TestDF78ReopenPagedParts` (J2 inline + research paged part records completed by the default engine), `FuzzDF78Assemble` (arbitrary splits incl. empty/tiny parts, with and without prefix state; ~65k execs, raw/fuzz-assemble.txt). 120 focused multipart/ingest tests pass (raw/tests.txt); targeted -race clean (raw/race.txt). No format change; old stores and records are read as before.

## Rejected / limits
- Reusing source chunk identities in UploadPartCopy: wall is MD5-bound (the part ETag), saving ≤20% CPU, and authority/representation readers do not verify per chunk, so a source digest would name unverified bytes.
- Per-part journal metadata (inline vs paged): <1% of lifecycle CPU in profiles; not pursued. Pooled read buffers: allocation ~1 B/B but GC <2% of samples.
- Small completions (segment route, <1 MiB) keep the incumbent re-ingest. With an object checksum claim (CRC) the prefix is not used (every byte must reach that hash).
- Completion of covered parts trusts the extension's earlier verified read plus a presence pin, as provenMultipart and deduplicated PUTs already do.

## Reproduce
`code/ab.sh base.test cand.test 3 'DF78(CompleteOnly|CompleteCold|CompletePar)' 4x [ZEROS3_INGEST_ABLATE=noprefix]`; `code/summarize.py out.txt`. Baseline binary: research/next with `zeros3_df78_bench*_test.go` copied in. Ablations: `noassemble`, `noprefix`.
