# MA2788: direct primary alone did not improve wide signed reads

Independent from the opt-in MA2786 window patch. This arm changes
`packPrimary` (authority sparse spans and representation fetches) to
use the current primary locator rather than collecting alternatives.
Keep existing length, bad-pack, hotter loose-copy and fallback checks.

A native 18 MiB fixture over untouched bytes from three libarchive
releases has 36 authority-rooted objects, 288 fixed 64 KiB pieces,
12 packs and four persisted locator runs. Verify and reopen passed.
Six rotating owner / identical owner placebo / candidate trials at
each of 0 and 32 MiB. All 11,664 signed requests (4 KiB, wider, whole)
returned exact source bytes. Physical files unchanged.

- Cache off: candidate used 5–8% more median paired CPU over the
  three passes. Locator row reads were identical (318/pass).
- Default cache: first pass 173 rows, then zero in both arms.
  Warm phase two triggered the timing gate (+13% CPU, five of six),
  but routing saw no persisted rows in that phase. Do not attribute
  its difference to disk lookup or extrapolate it to other stores.
- Candidate added roughly 7–9 KiB allocation per no-cache batch.
  The compiled current helper allocates a retained copy of the
  selected persisted row. Test value-return selection separately
  before concluding that all single-result lookup approaches lose.

No product patch sealed here; diagnostic generation and raw receipts
preserved. The real bytes and signatures say nothing about crossing
tiers; keep prior independent mixed-tier selection tests as controls.
