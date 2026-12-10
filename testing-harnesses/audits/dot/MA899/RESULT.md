# MA899: confirmed one avoided split-page allocation on signed short reads
2,688 actual signed native responses on pristine DF64, real integrity-checked SQLite databases from a separate dataset (four shapes, three range lanes, seven pairs). Status, length, Content-Range and bytes agreed. The tested shortcut applied only at <=4 KiB and only when a span lay inside an already verified split body; crossing a split header or using a larger request stayed on the original path.

| Tested split-page size | Allocated bytes saved per 4 KiB native request, paired median | Relative saved bytes |
|---|---:|---:|
| 4 KiB | 4,112 B | 1.2% |
| 16 KiB | 16,305 B | 4.5% |
| 64 KiB | 65,539 B | 13.2% |

The absolute savings align with the removed reconstruction allocation. Original DF64's larger per-request stream buffer dilutes the percentage compared with MA897. CPU was mixed; the 64 KiB-page 4 KiB body case was .858× CPU, but this does not imply the same benefit elsewhere. Header-touching and 64 KiB controls did not take the shortcut. [MA902](../MA902/PLAN.md) qualifies only ≥16 KiB pages with ≤4 KiB requests; hold smaller and any broader changes.
