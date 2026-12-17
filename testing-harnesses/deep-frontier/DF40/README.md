# DF40 · Lossless journal, metadata and small-object storage

**Verdict: DF40_EFFECTIVE.** Metadata per mutation falls 0.43x against DF39, and store bytes 0.80x, on a
frozen holdout. Reopen is 0.92x, replay 0.90x, writes 0.95x, peak memory 1.02x. All eight frozen rules pass. No
history is deleted, and every DF40 record form fails closed in older builds.
Engine `zeros3.go` sha256 `c33bf091…`; DF39 `a87a40f` was `4c796ba7…`.
[Design](DESIGN.md) · [Method](METHOD.md) · [Frozen rules](FROZEN.md) · [Ledger](LEDGER.md) · [Ideas](IDEAS.md) ·
[Reproduce](REPRODUCE.md) · [Audit dispositions](AUDIT_DISPOSITIONS.tsv) ·
[Compat matrix](raw/compat-matrix.tsv) · [Metadata bytes](raw/metadata-bytes.tsv)

## Engine changes (standard library only)
1. **B2 sealed history.** The journal prefix moves into immutable `journal/history/seg-*.zjh` segments (DEFLATE,
   frame-aligned 256 KiB blocks, CRC-32C per block, SHA-256 trailer) under a `history.zjm` descriptor. The raw
   prefix is punched. Logical offsets, frames and CRCs are unchanged, so replay, salvage and the ack watermark are
   the same. Publication is staged, verified, renamed, then committed by the descriptor; 10 SIGKILL cuts converge.
   `journal unseal` restores a dense log.
2. **B1 compact PUT payloads.** `ZJP1` binary V2 PUTs in v1 frames (fence `journalcompact`), lossless and
   re-framed byte-exactly in the screen.
3. **B3 binding.** The descriptor carries block hashes and SHA-256 tail state, so a checkpoint open inflates ≤ 1
   sealed block. Each open still hashes every segment and checks the descriptor's last-frame CRC (added after a
   surviving mutant). Sequential scans decode 3 blocks ahead.
4. **Phase C.** FB09 binary manifests (`manifestbin`) become the default for new stores: 585 → 313 B per version.
5. **Fences.** All three are lazy (marker `auto`; the feature is written just before its first record), with
   `ZEROS3_JOURNAL_SEAL`/`_COMPACT`/`ZEROS3_MANIFEST_BINARY=off` switches. Older builds refuse without changing a
   byte (DF39 by feature name). The forms are one-way once written, as J2 is.
6. **Pre-existing defect fixed.** Authority revert-all dropped journal-shape features, after which a J2 store
   refused its own replay.

## Results (holdout: H40-npm, H40-json, synth 200k×192 B, synth 30k×2 KiB; `raw/ab-holdout/rules.txt`)
| measure | DF39 → DF40 per mutation | ratio, geomean (worst) |
|---|---|---|
| journal directory / manifests | 488–543 → 117–231 B / 581–593 → 312–317 B | — |
| metadata (R2 ≤ 0.60) | 1071–1124 → 430–547 B | 0.434 (0.489) |
| store bytes (R3) | — | 0.803 (0.969) |
| reopen / replay (R4, R5) | — | 0.922 (1.229) / 0.899 (1.173) |
| write / peak RSS / gc+seal (R6–R8) | — | 0.947 / 1.022 (1.047) / 1.153 (1.552) |

## Qualification
| check | result |
|---|---|
| fast; root-qualify, strict | PASS; PASS 2230: 1982 pass, 248 policy skip (run 2; run 1 in LEDGER) |
| authority, strict, fresh | PASS both lanes: hook 1873 pass, 237 skip; native 109 pass, 11 skip; G1 ledger PASS |
| race (changed paths), fuzz, mutants | 99 pass, 19 policy skip, 0 fail · 3 targets × 60 s clean · 9 of 9 killed (final engine) |
| build | gofmt/vet/source maps clean; `-trimpath` build reproducible `d67786a9…` |

The final authority run acknowledges one prior failure, `TestFB03_ConcurrentSinksLinearizable`. It is a
pre-existing hook-lane race: under retire-all, DF39 failed it 13/60 and DF40 12/60 (`raw/fb03`, IDEAS 8).
Dot is still active (MA53, no CRITICAL); its findings are held by owner direction ([pointer](../DOT_BACKLOG.md)).
F8-001 and F14-001 gates hold. **Not done:** back-reference codec, manifest v3, segment merging, J2 sealing
([IDEAS](IDEAS.md)); none is authorized beyond DF40.
