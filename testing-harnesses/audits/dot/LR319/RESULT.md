# LR319: keep the small-budget write result, not a blanket cutoff

Two input geometries, four budgets, A/A plus bypass and two repeats per pin (96 native verified runs). Archive inputs are six exact pinned curl/nginx/jq release blobs from LR304; mixed input has cold packs of diverse lengths and codecs. Both were disjoint from LR318's original test fixture. All final 864 ordinary checked 4 KiB reads matched complete expected data.

- Archives at 2/4 MiB: page writes 1,177–1,275 / 1,688–1,693 → 579 / 835, about half. Proof remote bytes stayed essentially equal (A/A 28.37–28.47 MB; bypass 28.43 MB); warm GETs exact 6 / 3.
- Mixed at 2/4 MiB: page writes 2,707–2,782 / 2,951–2,952 → 1,413–1,424 / 1,480. Proof traffic within the A/A variation plus about 0.3%; warm GETs stayed six.
- At 8 MiB, stock sometimes retained more useful data: the mixed shape showed 3–4 warm GETs stock vs 4–6 bypass; network traffic was measurably worse than the best A/A anchors. At 16 MiB the archives' proof bytes nearly doubled and mixed proof bytes were up approximately 16–18% under bypass.
- Actual verified extents: 14.24 MB archives and 24.33 MB mixed. The useful band is workload/budget-specific. This tests page-write counts, not device write amplification or timing on remote links. Raw limitUsed is the engine's stock accounting, not an independent block census.

**PROMISING under substantial underprovisioning only; hold default policy change.** [LR320 confirmation](../LR320/FREEZE.md) targets a conservative per-Verify budget ratio on further disjoint inputs. No public knob and no weakening of verification.
