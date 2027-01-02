# DF260: ideas beyond the mission

- **Runs of edits for graphs.** A batch of a few scattered edges rewrites a leaf and its path in five partitions (some 55 KB for one LDBC event, raw/lab.txt). DF245's runs, merged by size and folded, would
  write a tenth, at the price that contents are no function of the graph alone any more until a fold. Worth it only for streams of single events; batches of some hundred already share leaves.
- **Places in blocks.** One record for each edge says where it is. Blocks of 64 neighbouring IDs would take a third of the bytes; after deletions and for IDs that a caller chooses they are sparse.
- **Constraints over paths and counts** ("a message has one creator"): a degree bound for each type and end is a prefix count that a batch and the whole check have at hand.
