# Wholly protected history plans need neither sort nor descriptors
MA3622 header reuse reduced allocations but slowed all-
protected plans. Instead lazily allocate the selection
vector and return immediately when no rows qualify. Add
a separate O(keys) keep-count proof: if every key has
at most its protected count, there is no need to sort keys
because no version receipts are emitted. Input rows have
already been validated by the existing snapshot decoder.
Compare the two approaches against a repeated stock and
exact actual prefix prune/reopen. No policy or layout change.
