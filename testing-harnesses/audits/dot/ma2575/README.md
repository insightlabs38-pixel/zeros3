# MA2575: keep another Store handle's remote work alive

Apply only over the active owner's section-1 preview d393d9458c
(exact engine 9ef84a7b...). A root-scoped lease follows each Store
handle. Retiring a nonfinal handle does not close their shared
client; the final handle still performs the existing tracked
drain. Concurrent same-root reopens wait for that final drain,
while unrelated roots proceed. Explicit administrative rotation
is unchanged. This does not attempt to solve cross-process cache
ownership or alternate path aliases.

Use the same MA2570 native signed read and require exact bytes
with no in-flight cancellation. Exercise final drain, duplicate
release, concurrent same-root and different-root reopen, the
existing disk restart and remote fault/Verify checks, and race
coverage. No writes to research/df88 or research/next.

Exact candidate engine `678f4aea5a402120a0cd4e7a39029fdb782737f3`.
Five focused groups passed in each of two runs and three race groups
passed. Both ordinary and race runs kept the second handle's
admitted signed range alive, read exact object bytes, and still
retired the client on final close. The warm restart, range fault,
and independent physical Verify controls passed. MA2577 separately
checks the whole owner section-1 lifetime suite. This is code-only
for the exact preview, not an official DF88 integration or seal.
