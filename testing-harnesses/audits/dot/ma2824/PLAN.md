# MA2824: cap-aware batch views on a genuinely dense maintenance fixture

After MA2820, compare the stock planner, unchanged views, and guarded
views that copy the candidate slice once only when its spare capacity
would retain more than 12.5% (with a 64-row floor). Keep exact group
boundaries and all prior threshold behavior. Report plan-only CPU,
allocation and retained slots separately.

Add an applied dense compaction seeded using native valid loose
CAS records from actual archive bytes. This is programmatic fixture
construction, not a claim about default ingest. Verify every final pack
identity, logical and physical byte count, exact ranges, and deep reopen
under all three arms. Preserve matched whole-pair receipts so a failure
or host pause does not erase the rest of the matrix.
