# MA1450: share the cold trainer's two DEFLATE compressibility probes

The legacy dictionary sampler and the COVER sampler both test the same first 8 KiB with independent DEFLATE. Three arms hold native read verification, actual read calls, selection, coding and stage bytes constant: stock, shared compressor only, shared compressor with a bounded digest-to-decision memo. The memo keeps no payload; a second source error is still observed independently. All 36 native packs verified and were byte-identical to their cohort's stock pack.

In these 44-record cohorts the memo removed all 44 duplicate DEFLATE probes, from 88 to 44 per stage. Sharing the compressor alone removed about 1.09 MB of allocation per stage in each cohort. The digest memo added roughly 10–137 kB over sharing alone, and end-to-end timing was mixed, especially nginx+jq. This supports a simpler allocation-first alternative with a small ordinal decision array; no default change is selected from these timing brackets.
