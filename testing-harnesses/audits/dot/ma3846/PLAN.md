# MA3846: clean most-recent remote index cache hit
On a verified parsed index hit, omit searching/deleting and reappending
when the key is already the last (most recently used) entry. Keep the
original forward search and eviction for all other keys; the reversed
lookup lost on uniform access. No format, bytes, verification, ordering
or cache-charge change. Qualify real verified stubs, exact order and
concurrent MRU hits, actual raw/blocked remote spans, the stamped
producer check, native race, both Linux builds and exact patch inverse.
