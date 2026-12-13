# MA2504: price the local read identity check, not merely the fast path

MA2501 isolated the benefit of positional reads without per-request reopen. Test a more conservative variant that checks the named source's identity before each shared-descriptor read. Exercise healthy concurrent exact ranges and a normal atomic replacement in a disposable folder; a byte-identical replacement must still be detected. Compare guarded and unguarded candidates with duplicate stock on real archive bytes. This validates method behavior and overhead only. A production change must preserve existing per-chunk hashing, final local mutation checks, signer behavior and zero-missing semantics.

## Result
Concurrent healthy ranges and ordinary byte-identical file replacement checks passed. Guarded 4 KiB reads were 1.87–2.14 µs versus stock 2.99–3.29 µs; 64 KiB was 11.39–12.70 versus 12.64–15.94 µs. The guard spent about 104 more bytes per call than stock but used three rather than four allocations. Unguarded was faster and remains inappropriate as a drop-in. MA2506 tests the actual signed path with the old reader as a fallback; this method does not prove a throughput gain.
