# MA1235: cold read-index duplicate-load attribution

After MA1225 held the warm LRU shortcut, measure the more expensive
duplicate route: a cold verified index is opened, read, hashed and
parsed outside the LRU mutex. Compare independent loads to one
in-flight result per existing path+digest key. Measure natural
concurrency and add an explicitly marked 1 ms attribution lane.
Use actual signed ranges through the loopback origin and immutable
published stubs, with same-key, distinct-key, and warm controls.
No negative caching, format changes, or rollout decision.
