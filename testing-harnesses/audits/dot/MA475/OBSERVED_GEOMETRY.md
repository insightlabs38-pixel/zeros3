# MA475: bounded predecessor ring geometry on actual input

Both baseline and candidate match synthetic chain visitation around eight capacity boundaries (sliding visible base and uint32 tag wrap). Each source also reconstructs 63 exact 4 KiB reads from modeled starts in eight native Lua, zlib, nginx and curl Zstd files. No wire bytes or whole-path hash geometry changed.

Across 346 modeled bounded starts, cumulative reserved ring bytes move from 2,996,830,208 to 2,328,297,472 (22.3%). This is a sum of ring capacities across independent requests, not a working set. By archive the reserved-ring savings range from 10.6% (curl level 9) to 40.0% (curl level 3). This does not measure the simultaneous heap, allocation volume including the rest of the path, or speed. Keep separate from MA472's hash-head savings. The next gate measures actual allocated bytes and re-verifies the exact restart path before retention.
