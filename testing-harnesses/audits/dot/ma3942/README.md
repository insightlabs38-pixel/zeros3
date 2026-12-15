# MA3942: distinguish dead packs from competing rewrites

Two actual native 27-candidate geometries, two fixture variants and
four bounded source budgets each, with real maintenance writes,
ext4 blocks, exact survivors and deep reopen. All 16 normal/race
pairs passed. Only the count guard changed relative to MA3908's
experimental bounded subset: fully dead packs cost no staging and
do not consume one of twelve competing positions.

- With 8 partial and 19 fully dead packs, three of eight budgets
  saved 4–8 KiB allocated blocks and about 8.26 KB actual writes,
  five tied. This recovers the small-geometry win that a guard
  counting all 27 would drop.
- With 26 partial packs and one fully dead pack, both arms actually
  rewrote live data. The guarded fallback matched stock source,
  writes and physical pack blocks in all eight cases. This is
  stronger than MA3918's 32× dead-only control.

The selector's modeled staging was bounded against the original
stock list, not against all near-full outcomes. LR955 demonstrates
why the later space gate can change that comparison, and MA3950
tests it natively. Keep this an experimental candidate; no active
default or multicomponent promotion.
