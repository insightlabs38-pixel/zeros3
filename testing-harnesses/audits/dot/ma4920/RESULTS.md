# MA4920: the digest growth savings are a narrow cliff

Mixed first-write and last-write length semantics and insertion ordinals matched across 4,096 operations at each initial hint. Real exact stats matched in normal and race for 1,000, 1,024 and 1,048 unique live chunks with duplicate references. At 1,024 the candidate avoided one actual slot rehash per scan (stock one, candidate zero); ordinary allocations went 1.892→1.879 MB and race 1.932→1.916 MB. The threshold cell had only 1/5 CPU and wall wins in each lane, and the flanking controls showed no consistent gains.

Hold the global table change. This verifies the allocation cliff rather than treating it as widespread or as a storage reduction. A later much larger fixture could evaluate the exact cliff's absolute cost if a real workload is observed near it; no further replay of this fixture is needed.
