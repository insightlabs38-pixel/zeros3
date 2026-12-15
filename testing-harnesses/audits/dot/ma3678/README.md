# MA3678: sparse Zstd head map is exact but did not route

The exact same broad hash keys, links, sentinel, and ranked
candidate order were checked against the dense table. The
probe bound and overflow-to-dense path agree; both native
normal and race compressed ranges reconstructed original
text and binary bytes.

Important negative: the conservative window/32 eligibility
guard selected zero of ten actual cold starts per family in
each repeated arm. Nothing was promoted because no tested
native scenario entered the sparse route. Measured range
timing or allocation differences therefore do not represent
benefits of a sparse table. The included portable probe model
calculates nominal table size/probe work only.

MA3696 compares actual sized allocations for eligibility and
records real routes and promotions. Keep the current dense
restart default unless there is an exercised win.
