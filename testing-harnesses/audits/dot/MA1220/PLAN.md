# MA1220: avoid scanning the LRU for already recent read indexes

Repeated ranges often hit the most recently used parsed stub index;
the current cache still scans and deletes/appends that key. Screen
a last-key guard and a last-two exact swap, separately. Check identical
returned pointers and full LRU ordering over same-key, alternating
top-two and rotating controls at 1/32/512/4096 cache entries. Does not
alter allocations, verified index data, cache accounting or eviction.
