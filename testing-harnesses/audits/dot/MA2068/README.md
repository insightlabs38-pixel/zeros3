# MA2068: would a request-local dictionary memo pay?
Use the exact MA2065 archive frame descriptors. Count matching ordered
source-range lists per object, with one, two or four LRU slots. Also
inspect adjacent primed frames, a stricter control than allowing all
frames in a full replay to share a dictionary cache. This is an upper
bound before existing compiled-program and CAS cache hits.

No exact repeats in the broad multi-segment dictionary lane. Single-window:
curl gets 32 KiB only from two+ slots (4.2% of dictionary bytes), nginx gets
none, and zstd gets 64 KiB (6.25%) with one slot, all in adjacent pairs.
These narrow cases do not justify retaining 32–128 KiB of scratch per
read body. No memo or warm read-policy change.
