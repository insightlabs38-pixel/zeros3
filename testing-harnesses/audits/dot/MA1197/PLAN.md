# MA1197: remove per-page wire buffer allocation without coalescing writes
The existing disk cache builds one temporary page-plus-CRC frame per put.
Try a fixed stack frame independently of admission policy. Same single
pwrite, exact slot offset and bytes, CRC, eviction and disk-pressure
checks. Interleave stock and alternative on small and wide fills with
full pages and a short final page. Compare process CPU and cumulative
allocation; qualify exact file bytes plus cold signed/restart paths.
