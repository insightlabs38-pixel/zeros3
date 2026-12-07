# MA528 complete: the scanner-only improvement is out of the selected overlay

576 real clean-store verifications, six processes including two same-binary alias runs. Three 4,096-key stores from common native semantics: flat compact journal (1.85 MB), flat JSON (2.72 MB), and compact ordinary sealed history (1.85 MB logical, 268,084 B sealed). All complete Verify results hashed identically across versions; every pinned file in the nontransient inventory remained byte-exact. Normal callbacks/startup are not timed here.

| Real Verify lane | Contiguous-CRC CPU | Same-binary alias |
|---|---:|---:|
| Compact flat | −9.1%, −6.5% | +3.7%, −0.7% |
| JSON flat | −8.6%, −6.5% | −8.9%, −9.5% |
| Compact sealed | +15.2%, +13.2% | +28.9%, +11.0% |

The clean flat compact case shows a useful improvement. The JSON effect does not clear its alias, and sealed timings vary substantially even without source changes. Allocation is stable in all three. The required two real settings did not qualify. Keep [MA523](../MA523/ma523-contiguous-frame-crc.patch) as a tested scanner ablation, do not select it by extrapolating synthetic frame-sweep savings.
