# MA325: Hand off slab ownership and copy only unresolved CDC tails

**Preview only.** Each file byte is read once. The scanner cuts all
complete chunks in a slab, copies only the unresolved tail into the
next slab, then hands the sealed slab to the digest worker. Descriptors
stay in native order. No mmap, source reread, or borrowing a live buffer.

| 32 MiB file | 1 MiB slabs, 4 workers wall / CPU | Tail bytes copied | Allocated bytes |
|---|---:|---:|---:|
| Repeated random block | .630 / 1.230 | 6.72 MB | 6.40 MB |
| Periodic | .568 / 1.091 | 0 | 6.34 MB |
| Go executable bytes | .791 / 1.366 | 7.81 MB | 6.40 MB |
| Go runtime source bytes | .756 / 1.305 | 7.67 MB | 6.36 MB |
| Mixed | .634 / 1.402 | 10.22 MB | 6.49 MB |

Seven paired rotations against the selected current scanner. The 512 KiB
slab arm needs only ~2.2 MB allocation but copies more tails. Two MiB
slabs copy less but spend ~12.7 MB and do not generalize. Wall improves
in several cells, while process CPU and memory increase; not a general
sync default. Bounded-pool scratch is a concurrency-level cost, not
retained store data.

All 210 compared traces preserve every native digest/length/offset.
Ten sizes incl. boundary/EOF and top-level read failures, three slab
sizes, and the targeted lifetime race check pass. No engine patch.
