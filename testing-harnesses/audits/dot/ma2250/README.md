# MA2250: Standalone bounded offload proof, without copying raw records
Apply this diff with zero fuzz to DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`
(engine blob `35aa81b3156f777d4d929b35fd3ea93998caff60`), not on top of other
remote patches. Patched engine `1290ab7db927475c6d5b97ab312cc5c72b68892a`.
Includes MA2240 bounded bundle and singleton support. The singleton cutoff is
still 2 MiB; this patch is not the wider threshold experiment.

Give the index builder an immutable view of the pack already buffered for
PUT. Large raw records are hashed directly there with the original whole-record
and grid digests. The read index only retains its own bytes. The generic
ReaderAt fallback, compressed paths, remote verification, 256 KiB retained
proof budget, and stub promotion checks keep the existing contracts.

MA2246 measured roughly 80% less isolated builder allocation on authentic
raw packs; the LZRC control was flat. MA2243 found no whole-offload wall
win and mixed total allocation on a localhost workload; do not extrapolate
the isolated saving. The qualification checks exact read-index bytes at two
object offsets, authentic bundle and fallback layout, retained proof cap and
current/history restores after close and reopen. See focus, race and Linux
build receipts.
