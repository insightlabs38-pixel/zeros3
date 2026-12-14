# MA3267: Do not clone part-less uploads for a reachability-only walk

The one-run trial removes manifest-shaped steps but still clones
session structs and maps for a mostly empty roster. In the exact
DF97/98 mark path, an empty upload has no chunk root, contributes
zero multipart part roots, and calls no root observer. Price
filtering these sessions **before** the copy, under the same
Store.mu snapshot, only in the standalone reachability capture.

Do not change the general upload snapshot, Stats session counts,
expiry candidates, live-graph epoch sharing, or signed LIST
visibility. Confirm exact zero/one/dense/mostly-empty cases with
and without observers, a real session that acquires its first
part, and grouped expiry/shared data across reopen. Compare
dense controls because unbounded append growth or a double map
scan under the lock could trade a benchmark win for worse
writer behavior. This is a follow-up independent of MA3262's
one-run representation, not a default change.
