# MA1523: measure a single-pack offload without a pre-read

At DF71/72 integrated source `7f46a23d99a45afe261c205eeb7067023cfeaf32`,
single packs use the pack ID in their remote name, but still pre-read
the whole input to compute its object SHA. Bundles need their input
digest to choose the key and are outside this experiment.

Test-only A/B uses actual signed upload and independent HEAD/GET to a
loopback ZeroS3 S3 endpoint. It compares separate pre-read versus
hashing the upload source in flight. The latter also verifies the
pack body ID at the footer boundary and the footer bytes independently.
Both arms retain original local layout/index verification; no sidecar
or stub is published by this test. All 12 operations match whole hashes,
length, checked body identity and complete read-index bytes.

| Raw release-derived pack | Mode | Local upload source bytes | Including index verification | Full readback |
|---|---|---:|---:|---:|
| 7,877,332 B Git | one PUT | 15,754,664 → 7,877,332 | 31,508,192 → 23,630,860 | 7,877,332 unchanged |
| 11,111,132 B FFmpeg | multipart, 9 MiB parts | 22,222,264 → 11,111,132 | 44,442,912 → 33,331,780 | 11,111,132 unchanged |

Upload-phase file-interface calls were 242→1 and 342→2. These are
bytes/calls measured at the local ReaderAt, **not** disk traffic,
lower network transfer, or lower total SHA work. Upload-only wall
ratios were .723/1.111/.860 (Git), .786/1.211/.856 (FFmpeg). The paired
medians favor streaming, but each has one reversal. Do not claim a
latency win from loopback. The next test is a separately qualified
candidate retaining actual readback and all local validation.

Reproduce at Go 1.27/linux-amd64 with the pinned source under
`recovery-df7172/src`, native phase helper/toolchain, and the MA1510
release inputs. Check input SHA-256 before running:
- Git 2.51.3 tar.xz: `8e6ff1adf702c26e75de1846498d00575ff7e9919305b38b4e27c5514062b13d`
- FFmpeg 7.1.6 tar.xz: `d1406dea139dba8b99409d78222272fe25fe30cc5dad7e11c70874f45e4ed17f`
