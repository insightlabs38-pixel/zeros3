# LR1124: ordered restore cleanup can avoid holding every path

The resumed copy stores a complete set of inventory paths solely to
remove extras after copying. Both its inventory and WalkDir use the
component-by-component order of backupPathCompare (not plain string
order: dotted sibling cases differ). A cursor merge against a second
authenticated inventory stream can in principle keep only the current
path plus the walk's own directory listings.

The deterministic model preserves the stock deletion set over 12,000
nested generated inventories and staging rosters, including missing
parents and dotted siblings. It assumes the exact same authenticated
inventory, preserves each subtree removal and performs no filesystem
writes. A second scan adds decode and I/O, so this is only a candidate
for very large resumes under a held heap cap. The native design must
verify the digest of the second consumed inventory before allowing
publication, preserve checkpoint removal and existing read errors,
and test interruption separately. MA4574's narrower per-path
ownership win does not require a second pass.
