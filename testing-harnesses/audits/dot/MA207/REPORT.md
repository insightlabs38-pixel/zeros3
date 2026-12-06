# MA207: Size grouped replay buffering to the remaining extent

**SELECTED**: the exact bounded-reader patch, not frame-offset caching
or the borrowed-buffer path. No replay, on-disk format, verification,
callback order, or durability change. Nonempty ranges allocate at most
the lesser of 1 MiB and the remaining bytes, with room for the header.
The same SectionReader still fences the operation.

| Native J2 StoreOpen, ext4 | Fixed 1 MiB | Bounded only |
|---|---:|---:|
| 1,024 objects; 462,088-byte log | 4,090,512 B / 3.07 ms | 3,508,880 B / 3.05 ms |
| 4,096 objects; 1,847,560-byte log | 9,086,384 B / 10.75 ms | 9,086,384 B / 10.62 ms |

Each binary had three rotated rounds, 30 opens per label, and 51
exact reads per open. Reported bytes are whole-open heap allocations,
not steady-state RSS. No consistent end-to-end time win. Pure borrowing
saved about 0.5 KiB and was slower in the smaller native case; adding it
to the cap reduced heap by only another ~0.6 KiB. At the scanner level,
borrowing lowered allocations from 1,548,528 to 1,048,816 B in one native
group shape but fell back with groups over 1 MiB. Offset caching did not
help across most shapes. Keep these experiments for unusually dense groups.

Visitation digests, final chain, retained payload and callback-error
equivalence held across four controlled group shapes. Native grouped
replay (including footer cut/reordered), sync failure, golden byte
format, and checkpoint-ahead refusal passed under race; official DF45
producer identity also passed under race with no regeneration. Archive-
backed signed test skipped without FBJ2_ARCHIVE; no substitute claimed.
Single-file standalone build and vet passed. Exact patch applies with fuzz 0.
