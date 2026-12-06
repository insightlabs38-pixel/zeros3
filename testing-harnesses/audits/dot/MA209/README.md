# MA209: Smaller seal staging without changing stored bytes

**EFFECTIVE, select the buffer cap only.** Size the source read buffer
to its known remaining input and the staged-file digest scratch to the
known body size. Keep both the complete file digest and descriptor
binding, post-sync reread, checked indexes, inflate/CRC, source byte
comparison, rename, directory sync and atomic descriptor flow unchanged.

| Matched native incremental J1 seal | Logical tail | Heap, base → cap | Median time |
|---|---:|---:|---:|
| 24 additional objects | 2,712 B | 3.32 → 1.22 MB | 4.32 → 3.20 ms |
| 512 additional objects | 57,856 B | 3.77 → 1.78 MB | 5.78 → 5.19 ms |
| 1,024 additional objects | 115,712 B | 4.23 → 2.34 MB | 8.35 → 6.39 ms |

Seven rotated pairs per tail had exactly the same bytes, descriptor hash
and 57 exact object reads after each reopen. Fifteen multi-mechanism
native cells (10 repetitions each) and 50 larger framed trials
matched compressed file/checkpoint digests per fixture. The 62.36 MB
framed case had unchanged heap and retained all verification; do not
generalize its sub-second timing to real storage or physical I/O.

Direct frame fill cuts ~12k allocations to ~250 on 12k objects but did not
consistently accelerate seal, and a slice-backed variant increased heap.
Moving the expected whole digest earlier preserved wire bytes but failed
to show a stable end-to-end benefit. The combined and bytes.Buffer
variants remain previews. Separately, repeated incremental trials without
fixed input had natural timestamp differences; use the paired clones,
not the unpaired descriptor hashes, for byte claims.

Native round trip, concurrent seal, compact frames, write-limit failure
and DF45 identity passed under race. Old-binary compatibility initially
couldn't find Git history; rerun with the read-only Git directory passed
with the process-kill matrix (36.075 s). Standalone build and vet passed.
See [reproduction](REPRODUCE.md) and raw qualification archive.
