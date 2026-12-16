# LR1058: which duplicate placements really need reclassification?
- [DBSP, VLDB Journal 2025](https://mihaibudiu.github.io/work/budiu-vldb25.pdf)
  separates a reference snapshot computation from its incremental form.
  The [2026 IVM benchmark manuscript](https://www.semantic-web-journal.org/content/benchmark-and-evaluation-incremental-view-maintenance-techniques)
  evaluates incremental join maintenance on graphs; its latency does not
  establish a ZeroS3 placement result.
- For DF117/118 pack classification with no loose override, a live digest
  has a requested tier and either a first copy in that tier or no such copy.
  If presence and requested tier stay fixed and the first copy changes,
  only old/new designated packs can change class for that digest. Losing
  the last target or changing the requested tier requires all surviving
  copies. New/changed packs are independently mandatory.
- Exact final class counts and moved masks in 393,216 single-digest
  transitions and 960 multi-digest cases. Example, 80 append cases at
  16 records/pack: narrow 117 vs conservative 4,837 affected pack calls.
  Request-tier flips stayed 571 for both. These are model work counts,
  not I/O or measured runtime. Incumbent may fall back to full classification
  for retirement; the conservative model arm is not a reproduction of
  its entire invalidator.
- Do not use without pinned pack identity, exact old/new target ordering,
  verified locators and independent carry validation. MA4434 stages a
  non-destructive physical duplicate-pack differential. No deletion rule.
