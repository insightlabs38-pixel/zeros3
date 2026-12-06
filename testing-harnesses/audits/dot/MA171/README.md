# MA171: avoid repeat decoding and oversized bundle inventories

**Select both independent changes in the audit chain.** Bundle source
read already produces a decoded manifest. The second decode was removed
while retaining its exact SHA-256, UUID, supported formats, CDC bounds,
and total-length checks. External bundle input still verifies and
decodes independently.

Planning uses the original append/sort for small or high-cardinality
inputs. It probes exactly 4,096 rows, keeps the map only when at least
half are repeats, and falls back to ordinary sort beyond 8,192 distinct
rows. The input occurrence limit remains separate from distinct entries.
Contradictions are reported after manifest collection, so later source
validation is not skipped. Canonical digest order does not change.

| Sealed archive-copy shape, P4 | Stock ms / MB | Parse only | Fold only | Combined |
|---|---:|---:|---:|---:|
| Target plan | 33.61 / 27.74 | 28.90 / 20.11 | 25.08 / 18.14 | 17.88 / 10.50 |
| Changes-only export | 76.51 / 55.84 | 70.00 / 40.58 | 47.31 / 36.63 | 35.60 / 21.37 |
| Changes-only verify | 85.16 / 75.33 | 69.55 / 60.07 | 79.00 / 65.72 | 59.40 / 50.46 |

Four rotated paired repetitions per mode. Archive-copy had 48,387
occurrences and 255 distinct digests. Its changes-only wire bytes
remained 288,080; full was 19,037,947. An earlier P2 version gave
61.52 → 30.46 ms and 55.84 → 21.36 MB on thin export. After the final
small-lane bypass, unique thin export was 1.56 → 1.42 ms with
0.674 → 0.569 MB; small elapsed differences are not guaranteed.
Full and changes-only output digests matched the baseline of every
native fixture in every mode. All 40 affected native top-level targets,
nine targeted race targets, standalone build and vet passed.
