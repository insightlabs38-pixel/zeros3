# F53 frozen held-out plan (written before any held-out data was fetched)

Pin d1a28c22c (engine ca04c184). Candidates built from disposable worktrees: A = f53-gf f0fe393bd (engine 6929c005),
B = f53-medium 84cffb876 (engine 482b676f). Binaries: raw/binaries.sha256. Host as in README. Everything interleaved
ABBA (pin, cand, cand, pin), 3 rounds, nothing else of ours running; medians reported with all values.

## Held-out workloads (different families from dev's Go release trees)
- H1: npm `typescript` 5.0.4, 5.1.6, 5.2.2, 5.3.3, 5.4.5, 5.5.4, 5.6.3, 5.7.3, 5.8.3, 5.9.3 package tarballs (JS text),
- H2: npm `@esbuild/linux-x64` 0.19.12, 0.20.2, 0.21.5, 0.22.0, 0.23.1, 0.24.2, 0.25.12 (ELF binaries),
  each checked against the registry's sha512 integrity, unpacked, synced into one held-out store, then `repack -apply
  -recompress` as on dev.

## B: scrub and online check read the medium
- B1 (proof): warm store, candidate scrub reads >= 0.99x the pack bytes from the device (child ru_inblock), pin about 0;
  cached_pack_bytes = 0 on this ext4; issues equal pin's on the clean store and on a damaged copy (same issue list).
- B2 (cache): page-cache growth of a cold scrub: candidate <= 1% of pack bytes; pin is expected near 100%.
- B3 (cost): candidate wall and CPU each within +10% of pin, warm and cold (medians of 6); device read amplification
  <= 1.05x; peak RSS increase <= 64 MB.
- Control: A/A (pin against a byte-identical copy) spread, same rounds.

## A: protection-set GF kernels
- A1 (exact): set files of `protect sync` byte-identical to pin at m=2 and m=4; packs rebuilt from sets byte-identical.
- A2: encode CPU at m=4 lower than pin by more than the A/A spread; m=2 within the A/A spread (no claim).
- A3: repair stage (lab binary, no closing deep verify), 18 domains m=2 (k=16): CPU lower than pin by more than the
  A/A spread; 8 domains (k=6): no claim.
- Whole `protect repair` (ends with verify -deep): reported, no claim.

A result outside these is reported as it is; nothing is retuned after the held-out run.

## Amendment, before any held-out measurement
The recompressed held-out store holds only 29.7 MB of packs (38 packs; typescript versions share most chunks and
compress 10x), so its timings are dominated by process start. Every cell therefore also runs on **H-raw**: the same
ingest without `repack -recompress`, 44 raw packs, 302.6 MB (the state before maintenance compresses them; scrub of raw
packs is bound by hashing, not inflating). Hypotheses and bars are unchanged; cost bars are judged on H-raw, proof and
exactness bars on both.
