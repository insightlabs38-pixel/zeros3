# MA930: Git prefetch sharply cuts local pack calls, but adds allocation and is not a default
Native pristine DF64; 896 measured signed whole requests, 4 source-backed OFS/REF archives, seven alternating pairs. Every response matched original SHA and length. The two layout states are pre-/post-explicit compaction. The original log labels the first "loose", but trace confirms it was already storing the relevant chunks in packs. There is **no true loose negative control** in this report.

- Baseline ~4,100 traced pack ReadAt calls per four replays. Ordered 24 and physical 24 both ~176–180 calls; physical 96 ~88–92. Stored physical bytes for these reads stayed at 1.0×; this is verified batching, not decreased data or network requests.
- Physical 96 after compaction: weak but consistent CPU .956–.971 and wall .927–.937 on these local fixtures, but 18.9–24.7% more allocation. Before explicit compaction Git OFS CPU 1.145. Smaller windows can slow some local streams despite reducing calls.
- Keep code as experiments. Test a genuinely loose control, different placement and simultaneous peer traffic before selecting a policy. Results are distinct from MA931 verified replay work.
