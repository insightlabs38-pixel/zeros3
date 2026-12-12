# MA2399: clean writer-count-only patch

The planner buffer consumed the entire input but reported zero bytes (MA2396). Fix the return value without moving a single write, changing alignment or touching hashing, authentication, or storage. This independent patch is not the bulk-append variant. Verify ordinary io.Writer consumption, empty input, piece boundaries, stock envelope hash/restore, DF84 reuse and retention checks, race and both Linux builds.


## Result

The isolated source blob is `58884b8b19f023cc177cb18094c898549ec6e47b` on the integrated DF84/85 pin. Its producer-stamped patch reapplied exactly. A standard copy reported and stored all 98,415 bytes; the actual encoder retained the exact stock 213,543-byte envelope and all 23 piece cuts. Four focused tests, two race tests, and both CGO-free Linux builds passed. The broader reuse controls ran without race as part of the focused suite; no bulk-append optimization or claimed optimizer speedup is included.
