# MA128 active: pack scrub buffer ownership and bounded allocation

Closed DF44_PARTIAL f59a37a6 and MA127 selected overlay 4d2ec55054703f2f58b81ca3a648e476da65b8d60f97cb5a650fa4067563767a. LR79 is an isolated wire study and does not change this source. Only audit/dot publication.

Read the full verified-pack path around verifyPackFileReport and its only acceptance/rewrite callback. Independently test borrowed bufio payload spans, a read buffer bounded by validated pack size, bounded decode scratch growth, and stack-format body digest comparison. Preserve complete body hashing, geometry and per-record SHA verification, error ordering, scan diagnostics, and early rewrite semantics. Buffers remain valid only through the callback. Do not change engine format or verifyPackExact's independent raw publication proof.

Use physically verified pack fixtures spanning small and large, raw, DEFLATE and scoped preset/native when available; compare exact outcome, callbacks, and malformed/short transport behavior with existing safe test helpers, then qualify ratio and allocations with warmed repeated I/O. Distinguish process allocations from live heap and syscalls.
