# MA4752: narrow contiguous remote read inside the staged writer

A test-only, unstamped derivative of DF121/122. In the real offline
raw carry, group adjacent records from a single sealed remote source
in spans capped at 128 KiB. Do not change global page settings.
Precheck tier/sole locator/no loose priority, recheck active locator
snapshot and retirement, check every record frame and payload SHA,
and use the exact stock CAS path when any check or fetch fails.
Serial raw stages only, no compressed or online eligibility.
Compare actual rewrites with stock, signed GET and deep verification,
remote requests/bytes and canonical output pack IDs. Inject one
non-retryable failed group range to prove fallback, not just selection.
