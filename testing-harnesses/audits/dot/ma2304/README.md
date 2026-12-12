# MA2304: reserve one exact tail for segment sealing
The live seal used to make a complete index and append the footer; Go allocates and copies when the index buffer cannot extend. The candidate pre-sizes one tail, writes the index at its start and the same footer at its end. Same one WriteAt, sync, proof, hard-link/rename and locator-publication order.

The probe constructs real durable segment files with upstream DF83 small objects, registers their entries with the actual segment manager, and calls ordinary sealing. All 54 complete sealed-pack SHA digests and independently verified index lists matched. Source pinned DF82/83, Go 1.27 ext4.

| Lane | Allocated bytes vs both stocks | Process CPU vs stocks |
|---|---:|---:|
| 31 records v2 | .890 / .891 paired medians | 1.157 / .906 |
| 16,384 records v1 | .686 / .686 | .911 / .982 |
| 16,384 records v2 | .686 / .686 | .952 / .992 |

Large seal allocation fell from 3,392,736 to 2,327,712 bytes, about 1.02 MiB or 31%. The small control timed inconsistently; no speed claim. This is seal allocation, not foreground PUT or full-store latency. Follow up with actual acknowledged PUT, concurrent reads, and crash recovery on the clean patch. Reproduce via bash ma2304/run.sh.
