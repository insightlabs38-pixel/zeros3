# MA777: Bounded snapshot file stat hint — screen passed

Exact MA766. The legacy read uses the same FileInfo obtained under the original lock as a bounded initial capacity hint (16 KiB–4 MiB), not as the file length or limit. A short file stays short; growth retains the original limit+1 behavior; missing files and exact descriptors, portable data and fileinfo agree. On tidy native large regular files this avoids ReadAll's intermediate growth and copy buffers. No disk format, I/O or availability claim.

| Native shape | Stored frame/index bytes | Configurable control CPU | Allocated bytes |
|---|---:|---:|---:|
| Small legacy, 16 entries | 4,790 | 1.004 | 1.000 |
| Legacy, 960 entries | 276,002 | 0.955 | 0.678 |
| Legacy, 2,880 entries | 827,312 | 0.933 | 0.673 |
| Paged, 960 entries | 270-byte index | 0.970 | 1.000 |

Nine equally interleaved rounds of 24 reads; allocated-byte gains 9/9 in both large legacy lanes, timing noisy. Shorter, longer, capped and missing file controls used ordinary local files with both paths. Standalone race qualification remains pending. The source fixture is a copy-in artifact, not an engine patch.
