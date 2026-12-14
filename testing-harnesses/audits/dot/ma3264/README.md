# MA3264: Independent body proofs can repeat one physical piece read

Use the exact DF97/98 engine with only a test boundary hook.
Build eight distinct valid pin bodies with one shared verified
8 KiB CAS piece and eight different tails. Use one pass cache
with a 1 MiB cap, enough for every piece in the fixture.

Serial proofs read the common piece from storage **once**.
Eight parallel independent proof contexts, held until all had
passed the empty pool lookup, performed **eight** storage calls
for that same piece. All eight complete body SHA-256 proofs
passed in each arm. Normal and race counts matched. The gate
isolates overlapping misses rather than relying on CPU timing;
this is not a measured default frequency, wire-byte or tail win.

Existing frame sharing and successful piece LRU hits are not
changed. [MA3270](../ma3270/PLAN.md) uses the same pass's verified
bytes to test one shared successful flight, exact full-body
proofs, and separate retry after a failed storage read.
