# MA1269: where the one-pass PUT work moves

**Outcome: attribute the change to preparation and send, not broader
verification.** Forty exact applied plans and signed ranges on native
packs, separate child origin, four crossed pairs per geometry. Preserve
source and verified remote bytes from MA1261. The 3 ms arm adds a fixed
delay at the local transport only.

| Single-pack case | Prep ms, old → new | Send ms, old → new | Complete paired median |
|---|---:|---:|---:|
| 0.97 MB, no delay | 1.03 → 1.37 | 4.69 → 3.84 | 0.954× |
| 15.74 MB, no delay | 13.10 → 17.36 | 46.58 → 28.50 | 0.884× |
| 15.74 MB, 3 ms test delay | 12.22 → 19.15 | 56.81 → 31.29 | 0.852× |

The isolated send phase improved in all eight wide pairs, while the
buffered pre-proof moves work earlier. HEAD/full verification and
publication did not change reliably. Complete time improved in three
of four no-delay wide pairs and all four with fixed delay, but the
unchanged multipart control also ran faster in three of four pairs.
Together with MA1261's slower wide median, this is useful phase
evidence without an unconditional end-to-end speed claim.
