# 201: exact archival journal frame-column representation

**Held promising reference codec.** F49-I1 sought a reduction in journal history space after superseded roots. Instead of discarding journal frames, evaluate reversible transforms preserving every byte and frame order, hence leaving existing recovery/audit information intact. DF143 exact owner source f668c49236441474132e17cf0bc7d65d3a42db9d, engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a.

Native actual 4096-write overwrite, mixed put/delete and long-key fixtures. Read exact logical J1 journal, group complete frames at incumbent 256KiB sealed block geometry, compare level 1/6/9 independent DEFLATE with two reversible reference transforms. Headers variant transposes fixed headers and separates CRC bytes while leaving payload order; typed-columns also groups by frame type and payload length and transposes sufficiently populated fixed-width groups. Reconstruct exact headers, payload, CRC and frame order from the representation; no lossy rewrite, no change to namespace, durability, recovery or native codec. All 27 actual panels decode each block byte-for-byte and verify the store.

| Workload | Raw bytes | Plain level6 | Headers level6 | Typed columns level6 | Typed reduction |
|---|---:|---:|---:|---:|---:|
| overwrite | 806168 | 478082 | 459801 | 408609 | 14.5% |
| mixed | 715305 | 422104 | 402798 | 381614 | 9.6% |
| longkeys | 653140 | 297952 | 282750 | 238664 | 19.9% |

Typed level9 ~398/370/236KB, vs plain level6 ~478/422/298KB. Level1 typed loses on mixed compared with plain level6, and the decoder's extra copying/allocations are material. Level6 observed decode 7.34/6.68/5.94ms vs incumbent plain 4.76/4.67/3.46ms; wall measurements are noisy, not a universal speed claim. Exact reference codec retained. A separate contiguous decoder study should test whether the extra cost can be removed before any native format proposal; archive compatibility and native sealed-journal replay remain unqualified.

Reproduce with actual owner source and both supplied test/helper files, ordinary TestBacklogSeal201Transform. This is an experimental reference within owned fixtures, not a native input format. Raw outputs and exit receipt retained.
