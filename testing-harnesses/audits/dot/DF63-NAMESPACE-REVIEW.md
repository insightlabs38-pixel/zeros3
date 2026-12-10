# DF63 review order
Base is closed DF63 `ed7845dbe22cbea82ff60203d6208f77333a4e24`. Nothing here is integrated or a blanket speedup.

1. [MA745 four-edit bundle](MA745/RESULT.md): guarded byte/string compare, direct replay-history snapshot, exact reachability capacity, and owned checkpoint archive UUID text. Twelve focused amd64 race tests; Linux amd64/arm64 standalone builds.
2. [MA749 projection add-on](MA749/RESULT.md): apply **after MA745**. Preserves exact root/observer behavior; uses only fully verified checkpoint histories with no overlay and ordinary unobserved scans. Fallbacks stay in the full decoder. Ten focused amd64 race tests and both standalone builds. Review this separately: it is larger and applies to a narrower workload than MA745.

Selected evidence: real restart-prefix optimization missed its gate ([MA729](MA729/RESULT.md)); native cache hits often were not at the shard front ([MA735](MA735/RESULT.md)); full replay-history allocated bytes fell 68–74% ([MA730](MA730/RESULT.md)); exact step reservation cut whole-scan allocated bytes 7.7–8.7% in the history fixtures ([MA737](MA737/RECHECK.md)); stricter shared-decoder projection saved 11.8% beyond the optimized control only on eligible histories ([MA746](MA746/RESULT.md)). **Do not add these percentages.** The benchmarks measure cumulative allocation, not peak RSS, and are not a full repo qualification.
