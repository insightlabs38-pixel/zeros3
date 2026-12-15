# MA3786: decode-trim evidence, broad prototype held

Actual Go ELF/PE function-table clips matched exact original bytes.
For the short early clip, the candidate stopped restoring later cell
values but checked their geometry; it skipped 9,312 ELF and 9,288 PE
row decodes per 12 reads with unchanged input demand. Compared with both
interleaved stock controls per round, median elapsed was 0.318x ELF and
0.215x PE; all five pairs won. Ordinary and race both preserved the
bounds-check result when the unused tail had an invalid length field.

The near-tail lane did not trim. The wide PE control slowed to 1.193x
(0/5 wins) despite trimming no rows. Hold this implementation: ordinary
full/wide replay must keep its original loop. No .pdata timing is
claimed: the selected test images' exception regions had no second
checkpoint. This is an in-memory real-executable region test, not HTTP
or physical I/O. Seek a cheap guard and separate actual .pdata control.
