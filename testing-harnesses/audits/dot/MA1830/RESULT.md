# MA1830: Raw staging window ownership on abort

The two-window MA1828 prototype on DF79 `22ab85f` staged 192 raw
64 KiB records with identical ordered index rows and exact pack hash.
The normal exact-pack verifier accepted the staged result.

With a 640 KiB staging budget, all 64 reads in the pending second window
completed before the function returned the budget error. Neither that abort
nor ordinary context cancellation returned a staged file or added a
temporary file. The same test also passed under the Go race detector.

This qualifies the window ownership and abort path in the prototype. It
does not establish peak resident memory, all cancellation timings, or a
production recommendation. Run the included Linux test against the
MA1828 generated engine and the campaign's signed-fixture helper.
