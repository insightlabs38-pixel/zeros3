# MA3868: remove two remaining CAR CID staging copies
Isolate append-into-section scratch for unchanged emitted CID bytes (v1
and v2, complete writes and partial clips), and borrow immutable SHA-256
digest bytes during derived index sort only when the existing parser
recognizes the exact prefix with a 32-byte digest. Bound current
preclassification to 64 distinct prefixes with stack scratch and keep
the original generic parser for uncommon or nonmatching prefixes.
Preserve identity exclusion, codec handling, sorting and tie order.
Exercise stand-alone arms and their combination. No wire format or
cache changes; see MA3836 for the separate width-only optimization.
