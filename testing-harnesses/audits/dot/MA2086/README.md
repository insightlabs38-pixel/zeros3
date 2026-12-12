# MA2086: selectively trim retained literal/residual backing
Extend MA2081 with an operation-slab arm. Keep native operations, but
copy referenced bytes to one exact-size buffer when decoded backing
is at least 25% larger than the result. Reexecute the same 4 KiB
spans and compare exact bytes. No production policy change.

On the wide reverse sweep the slab recovered 241 hits versus 174 with
plain exact backing and used fewer allocated bytes than the compiled
variant (1.88× vs 2.21× old policy). It still did not recover CPU:
reverse ratios 1.55 slab, 1.53 compiled, 1.51 plain exact. Forward
and striped cases saw no new hits and paid extra allocation (~23%).
Keep the lower-memory accounting patch without blanket slab copying.
