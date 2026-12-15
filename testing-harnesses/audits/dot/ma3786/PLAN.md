# MA3786: validate executable checkpoint tails without restoring unused cells

DF109 restores every function-table or exception-table column through
the end of the read window, although a small output clip only needs
the state through its last complete row. Try stopping column updates
after the requested row while continuing all existing row geometry,
bounds and tail validation to the same checkpoint. No change in body
demand, checked bytes, canonical tables, reader feature gate, or hash.

Price authentic compiled Go ELF and PE, both function-table and PE
exception cells, early/suffix/wide clips, and actual corrupted unused
tail geometry. Validate original bytes, reads demanded and active
skip counts under ordinary/race. Optimization must not skip a tail
validation or claim disk savings merely because fewer cells are decoded.
