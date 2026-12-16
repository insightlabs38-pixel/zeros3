# MA4284: clip the temporary copy even when a signed range crosses an opaque header

Clean composed alternative to MA4270, under one pristine DF110/111
producer stamp. Preserve whole payload authentication before output
and one writer call per segment, including when crossing the header.
Only a bounded, non-whole crossing copies the selected range; above
256 KiB and whole/empty controls retain incumbent behavior.

For the biggest opaque DuckDB page, isolated allocation per call was
about 401,968 B stock versus 562 B (2-byte crossing), 4,656 B
(4 KiB crossing), and 131,632 B (128 KiB crossing). All six
rotated elapsed pairs favored the candidate for each of those three
large-page ranges. Above the cutoff allocated bytes were unchanged.
On the 2 KiB Arrow fixture, near-whole crossings did not reduce allocated
bytes and sometimes ran slower, so don't generalize elapsed wins.
Backing reads and authenticated component counts did not change.

Both normal and race compare 56 differential cases and 12 exact
typed signed ranges per fixture, including above threshold, verified
source order, writer error and failure-before-output. Both Linux
builds pass with exact forward/inverse. Keep the patch instead of
stacking it with MA4270; no release default changed.
