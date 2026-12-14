# MA3250: Expiry visibility, whole-pack retirement, and rewrite are separate

Take the same local sealed pack fixtures as MA3245. Sum actual
4 KiB allocation through an independent hot pack directory census
and require agreement with the pack locator inventory. Expire
16 old sessions, reopen, then run dead-only GC with mixed repack
disabled. Finally enable at most eight source packs with the
production 50% live threshold.

| Pack target | Before | After expiry | After dead-only GC | After rewrite |
| --- | ---: | ---: | ---: | ---: |
| 8 MiB | 1,155,072 B | 1,155,072 B | 1,155,072 B | 151,552 B |
| 256 KiB | 1,167,360 B | 1,167,360 B | 294,912 B | 151,552 B |

Expiry itself deallocated no sealed pack blocks in either fixture.
The 256 KiB layout let dead-only GC retire three files, freeing
852 KiB without copying; the 8 MiB target freed none at that stage.
Mixed repack wrote 143,644 bytes in both cases, after which the
ordinary object, younger part and shared chunks survived a final
reopen byte-for-byte; all exclusive aged chunks were absent.

[DisCoGC, FAST 2026](https://www.usenix.org/system/files/fast26-bian.pdf)
motivated a read-only ceiling: 976 and 964 KiB of fully dead 4 KiB
record ranges, determined from whole-file-verified record offsets.
These are neither reclaimed blocks nor a proposal to punch holes.
The current pack body identity, index and checksum cover those
ranges, so altering them would invalidate the pack. No new format,
placement policy, or device-space claim. Both normal and race
reported identical values for all six measurements. Reproduce with
`bash ma3250/run.sh`.
