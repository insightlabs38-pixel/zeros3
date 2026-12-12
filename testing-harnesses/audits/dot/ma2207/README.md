# MA2207: Group prefetch across stubs in an actual origin bundle

Pinned DF81, one object with successive locally modified versions and a real three-origin offload, widest bundle four physical stubs. Stock groups by stub pointer; candidate joins ranges across the same verified object identity and keeps the configured prefetch gap. Cold page and parsed-index caches reset per arm, fixed ordinary gap with adaptive learning off, all 54 signed responses exact.

Whole: median 7→4 origin GETs (9/9), bytes 2,183,592→2,363,816 (+8.3%). Wide: 6→3 (9/9), bytes 1,458,176→1,638,400 (+12.4%). Short: identical 1 GET/32 KiB, and no joined stubs. Wall ratios 0.949 / 1.033 / 0.928 are not evidence of a blanket win. Grouping is useful only if joining across physical stubs does not create too much gap overfetch; next compare narrow aligned gaps while preserving the ordinary within-stub policy.
