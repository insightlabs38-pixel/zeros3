# Fresh dictionary-seeded LZRC screen holdout (DF102 D102-1)

**Hold; existing DF102 prospective gate not met.** Exact DF127 native codec and dictionary selection, using three fresh installed-public-asset families (KDE PNGs, PDFBox JAR + KiCad image tar.gz and a mixed family including public license text). File identities recorded in raw/corpus.sha256. Actual native CDC records, deduplicated per family, one native selectNativeDict call per family. The additional screen is the DF102 stride-8 version; record pricing uses the normal 1/16 limit and independent DEFLATE/raw fallback. Preregistered threshold: >=0.05% fewer final stored bytes on fresh image/archive-heavy workload; only if that passes, qualify actual cold-rebalance CPU <=1.5% increase and exact decode.

| family | logical bytes | native dictionary | stock record bytes | seeded record bytes |
|---|---:|---:|---:|---:|
| imagery | 11,693,724 | none | 11,693,724 | 11,693,724 |
| archive | 11,164,801 | none | 11,079,678 | 11,079,678 |
| mixed | 12,352,676 | 32,768 B | 10,097,816 | 10,095,687 |

Native selection rejected a dictionary on both already-compressed families, so the proposed screen has no opportunity without forcing a separate policy change. The mixed family's one extra screened block yields 2,129 final bytes saved (0.0211%, below H1). Additional screen/parse work was ~35.3 ms versus 585.1 ms for the stock screen/parse work in this pricing fixture; this is not a cold end-to-end CPU result. No native encoding change, no forcing new dictionary admission, no full rebalancing A/B after H1 failed. Retain DF102 original held-out evidence and this new reproducible negative result; revisit only if a different corpus or a cheaper cached dictionary-repeat screen yields a material prospective signal.

Reproduce by building the pinned engine with code/zeros3_backlog_seeded_screen_test.go and running TestBacklogFreshSeededScreen on the recorded assets. Exact file hashes and per-family counters supplied. Files are public installed software assets; no external provider or credentials used.
