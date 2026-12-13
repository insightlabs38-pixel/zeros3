# MA2507: qualify the snapshot memory-focused bundle

Combine MA2503's portable identity hash with the offline snapshot-page sweeper's no-retention option. Keep all root/CRC/identity validation, fail-closed behavior, writer and offline locks, and other snapshot consumers unchanged. Independently test actual portable snapshots, page sweep selection and safe refusal, ordinary restore and targeted races. This is the opt-for-memory alternative to the standalone hash-only diff: MA2505 measured lower live heap but no clear time advantage. No new mode, format, or protected-branch publish.

## Result
The clean combined engine ff145f91d1c3fddd45605282f0a86c90e7dd06e4 reapplied exactly. Five focused native tests and two races passed, including randomized actual page cleanup, fail-closed refusal and portable restore. The MA2505 heap and total-allocation tradeoff applies separately; this does not make the lifetime policy an unconditional throughput choice.
