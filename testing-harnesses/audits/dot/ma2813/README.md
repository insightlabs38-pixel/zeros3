# MA2813: reuse expected rows when verifying compressed staged packs

The writer already owns the exact index rows. Instead of
materializing a second slice, validate the staged index, compare
every canonical row, and check the same duplicate rule while
streaming. Then run the original record decode/digest and whole
physical body verification on those matched rows. Retain the
existing force-full-verify path and raw-pack verifier.

72 complete native build/publish/reopen cases matched pack bytes
and 864 exact signed responses. On 8,192 genuinely compressed
libarchive records, publication allocated ~459 KB less for each
pack format, about 16%, six of six. CPU was mixed (0.871/1.094×);
unaffected build controls also varied. No general speed claim.

Keep the diagnostic and qualify a clean large-compressed-only
version, including existing dictionary and repack controls.
Nothing changes the format, record validation, or digest checks.
