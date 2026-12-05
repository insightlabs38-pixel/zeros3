# MA71: exact DEFLATE translation read and compiler
DF39 a87a40f2, primary coverage 100,149–101,762, translateSourceBlock
through deflateTranslateRead. Reconcile DF8/DF10 detached compiler and exact
native tests; LR42's ZIP seek is a different range layer.
1. Build exact raw and dynamic/fixed/relative replay fixtures, including
   non-byte-aligned starts/tails, many tiny frames, compressed holdouts and
   narrow ranges with heavy archive proof. Record packet/plan hashes,
   reconstructed bytes, input fetches/bytes, allocated B and local CPU.
2. Inspect repeated frame layout walk after immutable parse, source-table
   decode lifetimes, source member read coalescing, buffer/prior-bit stitching
   and output allocations. Measure component and native whole/sparse effects
   separately. Never skip hash, exact header, read-work or tail validation.
3. Inspect compiler catalog allocations, exact candidate selection and detached
   entry pricing; retain negative results when changing writer geometry costs
   space or proof. Separate any tested CPU-only patch from wire-policy work.
4. Run available upstream native DF8/DF10 applicability tests, new exact
   direct and end-to-end controls, race and fail-closed paths as applicable.
   Do not count optional external-corpus skips as passed.
