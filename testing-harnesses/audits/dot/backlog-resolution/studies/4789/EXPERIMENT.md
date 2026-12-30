# Original ART bounded signed-key range oracle

Ten exact original DuckDB indexed checkpoint sources (six prior facts, two signed random holdouts, two actual duplicate-key sources). Independently query SQL for 200 original range intervals, including unbounded, signed extremes, inclusive/exclusive singleton and empty intervals, and deterministic small key sets. Exact ordered binary key/physical rowID hashes; 216,439 result rows (204,973 full-range rows). No external index node geometry supplied to native range traversal.
