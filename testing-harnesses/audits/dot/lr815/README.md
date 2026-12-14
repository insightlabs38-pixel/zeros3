# LR815 · Seal index costs disk but avoids substantially more reopen I/O

Two genuine ext4 sealed groups, 21,846 canonical record rows, were
copied to synced private shadows with deliberately invalid native
headers. Omitting the duplicate index reduced allocated block bytes
2,908,160→2,105,344 (27.6%) **on these two small-record sealed groups**.
It did not save object-data bytes.

The native checksum-validated stock seal read requested 808,010 bytes
across both groups, versus 2,097,248 for complete frame validation.
All three reconstruction arms returned identical ordered locations.
Exact-size full scanning used 16.6% more allocation and was 19% slower
warm and 26% slower page-cache-cold in paired median wall
(1/7 wins per lane). Stock-style growing input was worse. All sampled
private pages were resident or zero before the respective trials;
device cache behavior was not measured.

Hold removal of the seal. The shadows do not constitute a format
or durable commit protocol. MA2906 instead addresses selection of
fully-live native victims without changing the seal format.
Reproduce with `bash lr815/run.sh`. Literature and setup in PLAN.md.
