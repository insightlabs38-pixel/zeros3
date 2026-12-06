# MA207: Grouped journal replay copies and fixed read-ahead

Compare stock group copy, borrowing the current reader buffer when a group
fits, saved per-frame extents, and the combination. Add bounded read-ahead
sizing for small valid ranges. Keep checksums, chain validation, frame
sequence, callback and error behavior, portability, and retained payload
ownership byte-for-byte. Verify legitimate native grouped frames across
the read-buffer boundary and actual J2 StoreOpen without a checkpoint.
Measure focused namespace replay, never remove durability or proof work.
