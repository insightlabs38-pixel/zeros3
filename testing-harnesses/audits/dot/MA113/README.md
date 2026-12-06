# MA113: CLR inverse layout materialization

**EFFECTIVE for allocation, no consistent whole CPU win.** Prefer the simple exact-layout-count reserve, not the combined benchmark variant. Both passes and their physical getter calls stay unchanged; public wire is unchanged.

| Native decoder | Base → exact reserve allocated bytes | Allocation count |
|---|---:|---:|
| Newtonsoft 13.0.4 | 23,694,208 → 22,576,024 | 102,577 → 102,558 |
| System.Text.Json 10.0.4 | 24,004,272 → 22,894,285 | 100,251 → 100,232 |
| Immutable 10.0.4 | 11,227,360 → 10,584,317 | 40,333 → 40,316 |
| DependencyInjection 10.0.4 | 3,073,005 → 2,929,669 | 13,812 → 13,799 |

- **Exact reserve:** count layout and selector records using the original predicates, plus all Blob markers and one string marker. Compensates for most growth copies; it yields 92.7% of the fully combined allocation saving on Newtonsoft. Preserves append order and error/read behavior.
- **Stable ordering:** the two noninterleaving ordered regions plus final string marker can be sorted 169.1→17.7 µs on Newtonsoft's isolated stage. Its lower absolute cost and mixed native timings did not justify stacking the new sorter. Keep its patch and 12,000 stable-layout controls. Type-specialized stable sort alone was also priced.
- **Other controls:** reference streams sharing one temporary arena were exact, with a small allocation reduction; output has separate backing storage. Values replay keeps only RVA codes but saved ~82 KB on Newtonsoft, with no broad timing win. Both remain experiments.
- Exact getter and fault parity: five authentic/historical shapes, 160 reused/ordinary/error/length-change scenarios (17,952 callbacks) and 75 layout-stream cases. Complete ordered native suite compares all 174 cells from 29 sources in selected and combined modes. Reused-buffer getters and negative layout receipts remain exact.
- The code/benchmark variant named preferred in early working files means reserve plus sorted runs, not the final selected source. Final selected patch is capacity.patch. Full and combined timings are preserved to make the selection auditable.
