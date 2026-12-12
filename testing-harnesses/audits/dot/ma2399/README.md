# MA2399: clean writer-count-only patch

The planner buffer consumed the entire input but reported zero bytes (MA2396). Fix the return value without moving a single write, changing alignment or touching hashing, authentication, or storage. This independent patch is not the bulk-append variant. Verify ordinary io.Writer consumption, empty input, piece boundaries, stock envelope hash/restore, DF84 reuse and retention checks, race and both Linux builds. Pending.
