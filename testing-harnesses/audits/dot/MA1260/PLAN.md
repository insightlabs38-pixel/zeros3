# MA1260: prove a replay body cannot release an active source read

The reader-backed single-PUT memory result needs a separate lifetime
contract. An HTTP transport can close a request body concurrently
with Read. Test a body wrapper with a fresh SectionReader per attempt:
Close marks it closed without waiting on the file, while the source
owner waits for a distinct drained signal before closing or reusing
the shared file. Verify positional reader replays and a controlled
local read/close overlap under race. This is a standalone ownership
primitive, not a signed request-runner or engine patch.
