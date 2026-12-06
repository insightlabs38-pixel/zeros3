# MA186: move small raw views into already-owned decode capacity
Independently qualify only the existing-arena slack option over MA184, without inheriting MA185 preview or leasing extra bytes. Keep ordinary raw, decoded-only and serial reads unchanged. Verify bounded copy sizes, mixed whole/unaligned range data and current SHA, early close, fallback, and paired signed GET latency.
