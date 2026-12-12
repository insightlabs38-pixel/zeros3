# MA2081: measure real re-decodes under the frame budget
On MA2077's exact constructed 512-frame envelope, execute each requested
4 KiB slice with the native frame decoder and native operation executor.
Four rotated samples, independent body-local caches. The compressed-guess
arm is the old under-accounted policy. Decoded-capacity and packed-local
arms both fit the soft 8 MiB budget. This is an in-process pressure trace,
not an HTTP, filesystem or typical deployment claim.

| Trace | Actual charge CPU / old | Packed-local CPU / old | Repeated hits old / actual / packed |
|---|---:|---:|---:|
| Forward | 0.934 | 1.079 | 0 / 0 / 0 |
| Large reverse sweep | 1.453 | 1.560 | 512 / 174 / 254 |
| 64-frame repeat stripes | 0.919 | 1.002 | 1,024 / 1,024 / 1,024 |

The actual-capacity policy retains local stripes but must re-decode part
of a broad reverse sweep. Full local program compilation recovers some
hits but allocated 2.21× the old arm in that sweep, versus 1.66× with
plain native re-decode, and did not offset the CPU cost. Do not move
all local frames into the compiled format just to recover modeled hits.
All executed byte ranges matched their target slices.
