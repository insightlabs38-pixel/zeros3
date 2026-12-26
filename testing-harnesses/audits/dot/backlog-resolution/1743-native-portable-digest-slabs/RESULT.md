# Accepted same-lineage supersession of #358: bounded slabs

Exact accepted1740 parent5308f9b8f3324afa1f9b24fe01d7272db19125cc. Final engine089972f154cd5b417731732dc3760745eceb7589 SHA256 e4289c60d463a1b6ff06f2b5b48632e4fb318a30eb2bf72a09360953ed8ec330. Native ordinary/race/producer update+verification and exact replay PASS. Separate lineage only, no additional accepted slot.

Bounded fixed slabs replace repeatedly growing contiguous frame buffer; exact portable SHA/CRC and incumbent large-frame streamed fallback retained. Actual paired old helper vs new same fixture: long512 allocation1.268→0.655MB, long4096 9.948→5.144MB (~48% less); typical8192 3.897→3.432MB, typical32768 15.56→13.66MB. Typical32768 median27.21→23.21ms; long4096 median18.48→13.55ms; timing noisy but no reliable whole regression. All ordinary/long catalog sizes, forced cap fallback, canonical digest and deep exact. This resolves prior long-key frame growth allocation caveat without disk spool or new format.
