# MA1409: use the existing exact proof for fresh all-raw offline packs

The stage already computes the exact writer body SHA. Give it to the existing publication helper in ordinary offline repack, where its existing all-raw/ablation gate can verify raw payloads once while still proving every header, entry, footer and payload. Any coded output retains the ordinary full decode/proof. No checksum is disabled and no format changed.

| Native paired fixture | Proof median | Whole repack | Total allocation |
|---|---:|---:|---:|
| Many small raw records | 2.66→0.82 ms | 23.22→20.13 ms | 13.97→13.14 MB |
| Large raw output | 26.91→7.37 ms | 65.80→47.84 ms | 49.79→40.15 MB |
| Coded control | ordinary proof in both arms | timing mixed; not a mechanism change | ~26.5 MB both |

Both raw shapes improved in all five paired proof and whole-repack rounds. Eight large raw packs per run used exact proof; coded control had zero exact-proof invocations. All 30 reopened stores passed deep verification after explicit history pruning, with matching exact pack IDs and sampled current data. The experiment was measured only in ordinary offline repack. Its test guard is not an offline classifier; the clean qualification requires an explicit scope marker. Standalone normal/race/crash/build qualification follows.
