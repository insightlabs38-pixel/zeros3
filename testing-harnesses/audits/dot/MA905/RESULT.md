# MA905: CARv2 builds an avoidable derived index on its first body range
Native DF64; 4,160 measured signed local ranges in 26 cells, all byte- and Content-Range-exact. Cold here bypasses only the CAR parsed-recipe cache; it is not a disk-cold or cross-network test. The derived index still builds on every cold index or crossing range in all four arms. Warm cells are seeded before measurement.

- Lazy-index only: on the 16,384-section padded CAR, cold header, early body, and padding CPU ratios 0.260 / 0.242 / 0.245; allocation ratios 0.718 / 0.730 / 0.731. Index builds fell from 8 per batch to zero in each. On 383 sections, cold header/body CPU 0.635 / 0.651. Cold wide index/crossing CPU 0.933 / 1.008; the narrow index paths are noisier. Warm work already amortizes the index; do not extrapolate cold gains to it.
- Payload-size memo only: warm 16,384-section CAR header/early/late/cross/padding/index CPU ratios .282/.436/.658/.639/.661/.772. Cache bypass still scans once per request. Identity of the bytes was checked throughout. Keep this study separate: the incumbent section-length walk allocates when it calls varint encoding just to obtain length. Compare allocation-free counting before adding retained memo state.
- The tests cover CARv1, no-index v2, narrow and wide derived v2. Independent clean lazy-index qualification and partial stored-index control are staged in MA907. No production integration or format change.

The compact raw tables retain every metric; reconstruct the original format by re-running the supplied test for the reader script. 
