# MA2042: duplicate disk-cache initialization on cold signed reads
DF80/DF81 instrumentation counts actual cache opens, not requests
or cache hits. A fresh OpenStore left it to the first signed GET.
With 1,024 ordinary prior cache file entries, one reader opened one
cache. Both pairs with eight and 16 readers opened two caches while
serving exact ranges from one final store. Without prior entries
only one of the concurrent waves opened two. No new engine code
selected; MA2043 compares coalesced construction and signed results.

Wave wall times are noisy; duplicate scanning is established but
its end-to-end latency cost is not yet. Fixture is isolated ext4
and signed loopback, no real traffic or customer cache.

Copy the MA2018 ext4 fixture helper and this test into temporary
source after generator. Set MA2042_EXT4; run TestMA2042ConcurrentFirstSignedCacheOpen.
