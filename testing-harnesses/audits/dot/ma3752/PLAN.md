# MA3752: clean bounded root ticket FIFO

Pin the exact DF106/107 source and lift only the independently verified
MA3722 generation-ticket and bound. Retain original root signatures,
FIFO order of live distinct entries, and bytes used for entry charging.
This fixes stale root IDs evicting newer incarnations and bounds retained
quiet tickets without touching stored data or other caches.

Check exact focused current-incarnation eviction, quiet repeated
replacement/drop mixed kinds, signed actual root publication/replacement,
B8 cross-format authority and DF107 integrity. Use a single exact producer
stamp, forward/inverse and Linux builds. This is the measured simple
copy-compaction baseline; test a potential in-place replacement separately
rather than bundle another unqualified mechanism.
