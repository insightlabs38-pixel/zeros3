# MA3326: Index only retired candidates for sparse history removal

In isolation on 180,000 retained rows and 128 removed digests,
the original survivor map allocated 20,988,376 B versus 9,512 B
for the inverted witness map. Without overlap, median time was
15.79/17.17 ms in stock controls versus 1.87 ms; with overlap,
23.89/23.77 ms versus 2.62 ms. For a singleton no-hit, direct
matching used no scratch and took 1.21 ms versus 18.32/21.90 ms.
One stage exercised a 90,000-candidate stress case, not a normal
prune-frame size. These are membership costs, not whole-prune time.

216 ordinary samples preserved retirement order, repeated matches,
current/retained aliases and the zero sentinel. Real precise
cache purge and restored roots passed ordinary and race checks.
[MA3331](../ma3331/PLAN.md) qualifies the guarded exact candidate
while retaining the incumbent dense route.

[Normal](raw/focus.log) · [Race](raw/race.log) · [Receipt verification](raw/receipt-audit.txt)
