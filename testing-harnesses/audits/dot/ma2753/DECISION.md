# Sort only eligible group IDs, not struct pointers

MA2746's pointer sort saved the no-victim control but lost 7/8
sparse-history wall pairs. Collect selected scalar sequence IDs,
sort them in the original order and resolve only those IDs
under the read lock. Re-run the exact native no-op and actual
multi-generation rewrite/reopen corpora with stock and pointer
controls, and evaluate the deciding-tomb history check independently
relative to the ID arm. Measure lock-held selection separately
from total compaction. Only select changes with exact outputs,
a no-op benefit and no repeatable adverse sparse/wide rewrite lane.
