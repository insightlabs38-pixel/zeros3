# MA1374: reuse LIST scratch on the existing compressed packs

Pinned DF71/DF72 with MA1370 as the read baseline. Clone each input, independently repack with normal two-worker compression, and require identical content-addressed pack filenames. The comparison only toggles bounded input/output scratch for verified hot DEFLATE and preset manifest records; storage policy is untouched. All 70 signed responses matched exact XML.

| Case | Wall median ordinary / scratch | Scratch faster | Allocation ordinary / scratch |
|---|---:|---:|---:|
| 1 KiB plain | 3.16 / 2.55 ms | 6/7 pairs | 1.35 / 0.96 MB |
| Repeated 600 B metadata | 4.14 / 3.00 ms | 7/7 pairs | 1.98 / 0.89 MB |
| Opaque 600 B input (base64 metadata) | 15.25 / 14.14 ms | 5/7 pairs | 2.94 / 0.96 MB |
| 4 KiB plain, already eligible raw | 1.81 / 3.39 ms | 4/7 pairs | 0.860 / 0.859 MB |
| 2,700 B metadata, above scratch limit | 7.96 / 7.35 ms | 6/7 pairs | 4.36 / 4.36 MB |

No qualifying coded reads were added to the two control lanes; treat their timing shifts as run variability, not benefits or regressions. The prior MA1373 attempt assumed tiny fixtures always compressed, which failed when that fresh fixture had a raw sample. This run uses observed gates and deterministic rich/opaque controls instead. Qualification remains separate; allocation savings reproduce across three eligible lanes, not all LIST workloads. No new format, codec, or write policy.
