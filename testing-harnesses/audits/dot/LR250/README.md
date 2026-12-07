# LR250: price class-aware prior dictionaries, not only larger dictionaries

**Completed screen; no engine patch.** On four pinned release pairs, choose up to 512 disjoint 1 KiB samples per predeclared prior-release file class (code, text, build). Compare a matched global dictionary trained from exactly the same pooled samples, per-class training, and a choice of either. A target frame needs 60% byte coverage by one recognized class to use it. Evaluate 512 B, 1 KiB, and 2 KiB dictionaries, 4 and 16 KiB frames, and two disjoint target windows up to 3 MiB. None trains from the target release. Independently charge stored dictionary bytes, framing, and index tags; the compressed dict is a standalone object and can outlive the prior release. A small optimizer pays for active subsets within each predeclared policy, and always has an all-independent escape.

432 cells with 221,184 actual exact 4 KiB range checks and cold-byte assertions. At a 1.5× hard cold-frame allowance:

| Policy | Smaller cells / 48 | Median saving | Maximum |
|---|---:|---:|---:|
| Matched global | 32 | 0.29% | 5.22% |
| Class only | 39 | 0.63% | 9.59% |
| Class or global | 39 | 0.63% | 9.64% |

Class-only beats matched-global in 35 cells, ties in 9, loses in 4. The later curl 4 KiB case with 1 KiB dictionaries goes from 1,096,079 B independent to 1,063,793 B matched-global and 990,923 B class-only. Cold p95 is 3,542→4,093 B (1.16×). Allowing both saves only 522 more bytes there but raises cold p95 to 4,616 B. At 2×, class-only's median saving is 1.43% and its best is 13.0%; at 1× no method beats independent. Small medians argue against broad default use. Compare against ZeroS3's actual packed bytes before proposing a format change.

Use original gzipped releases in raw/releases.sha256. Invoke `python type_conditioned.py <old.tar.gz> <new.tar.gz> <name> ...` for curl 8.22.0/8.23.0, nginx 1.28.2/1.28.3, Lua 5.4.8/5.4.9 and zlib 1.3.2/1.4. Unpack receipts with `base64 -d raw/type-conditioned.jsonl.gz.b64 | gzip -dc > type-conditioned.jsonl`, then compare the digest in raw/jsonl.sha256. See [LR249](../LR249/README.md) for the prior scalar dictionary and source comparison. These encode exact tar plaintext bytes, not the original gzip frames or production physical packs.
