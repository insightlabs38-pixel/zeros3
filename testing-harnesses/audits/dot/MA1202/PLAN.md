# MA1202: verify same-bundle request joining on real signed cold reads

Compare stock independent pack scheduling, joining each bundle through
stock's full merge gap, and a page-union candidate that preserves each
pack's original merges but does not add cross-pack gap bytes. Match
identity by root, remote key, recorded object SHA and size. Alternate
arms across six iterations of whole, interior and local prefix reads
on curl, Pingora and a pinned SQLite holdout, bundled and unbundled.
Count actual GETs and response bytes, not planner estimates. No recall,
admission or proof changes. If disjoint-span transfer or slow-fill
behavior gets worse, retain the competing variants only as experiments.
