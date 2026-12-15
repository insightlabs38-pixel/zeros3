# MA3922: actual signed COPY grouping explains the reuse split
Six proved signed descendants, one/four frame across shared and
disjoint native CAR bases, emitted exact signed ranges/whole without
authority fallback. All 30 geometry rows and direct-context fetched
rows agree ordinary vs race. The signed requested clip remains under
16 KiB. Callback totals are requested base intervals, not pack bytes.

The compiled single frame visits a base only once: 2 grouped calls
for two bases, 3 for three. Four frames issue 8/12 calls, repeated
within the same request, giving a residency opportunity. Four-frame
disjoint two-base direct descendant under same signed recipe:
no reuse 220,308 B, one slot 220,308 B, two slots 55,077 B (as
per-base). With three disjoint, two slots fetched 363,648 B,
while per-base needed 90,912 B. Shared-digest four-frame holds
35,644 B fetched with either shared mode.

This narrows the real mechanism: repeated frame-local visits,
not one cache hit per originally alternating COPY operation.
Test bounded higher associativity and retention separately;
MA3930 keeps an aggregate 256 KiB maximum. No blanket default.
