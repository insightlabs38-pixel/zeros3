# LR798: Paired planning and warm verification of reordered archives

Native engine blob: `3ad74f023cff560ffacf2752cc4fb0a0892f1f4c`.
Two real extracted CMake release tar streams form controlled two-object
rotations or aligned controls (not naturally reordered releases). The timed
phase is planning and reading/hashing after setup, not initial deep scanning.
Budget: 64 MiB decoded data. Six AB/BA pairs per case; all original hashes,
sizes and reference counts match. Index-derived stored bytes are not measured
physical disk traffic. Fixture paths and raw data are in the launcher/receipt.

| Lane | Read calls | Indexed stored bytes | Total allocated | Paired elapsed |
|---|---:|---:|---:|---:|
| Rotation | 1,921 → 1,385 | 261.26 → 181.60 MB | 270.10 → 188.22 MB | 0.966×, 5/6 wins |
| Aligned control | 1,248 both | 164.14 MB both | 169.88 MB both | 0.976×, 4/6 wins |

Rotation planning itself costs 2.14× on the paired median (submillisecond).
Treat the modest elapsed difference as inconclusive given one large outlier
in each lane; the read and allocation improvements are exact across the
rotation pairs, and the aligned control never takes the alternative path.
Keep this experimental: the fixture deliberately pressures reuse, and neither
cold I/O nor multi-window production verification has been timed here.
