# Branchless locator with direct validated construction

P24 won the memory-oriented gate, but its diagnostic constructor
allocated a full dense table and then compacted it. Keep identical
point/batch lookup and exact overflow fallback while constructing
the compact resident table directly from bytes already validated.
Retain all original fingerprint CRC, sortedness, range and
row-location checks. No format or disk-byte change.

Repeat known 262K/524K physical seeds and hold out 131,072
unmodified 64-byte windows from three pinned libarchive releases,
a distinct authentic byte corpus. Compare exact owner and clean
compact against a byte-identical owner placebo. Require matched
indexed descriptors, rows fetched and 512 decoded payload samples
per replay. Measure allocations during open in addition to retained
bytes. Use the earlier memory/8%-loss gate; only seal if holdouts
support it, and state remaining CPU tradeoffs.
