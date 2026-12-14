# MA3188 · Re-prove a restore-session index instead of rebuilding duplicates

Opening four sessions over one immutable archive currently decodes and
indexes the same bytes four times. Test sharing only the immutable key,
UUID and digest arrays from a live, same-ID session. The new session
still hashes the current frame and physically rereads and verifies every
member page from that exact original proof. File attributes alone do not
authorize reuse. On any mismatch or missing proof, fully decode with
the original errors. Each token retains its own expiration and original
session-count and byte-budget charge. No persistent proof or index cache.

Use authentic CMake paths referencing a bounded real manifest pool,
four independent signed sessions and fresh processes, plus ordinary
missing-page refusal under an already opened session. Match signed
descriptors, independent token close/expiration and exact readback.
Report actual open allocation, live Go heap and amount of recent proof
work; no saving for a first/distinct snapshot, no new wire format.
