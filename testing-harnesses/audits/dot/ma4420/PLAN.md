# MA4420: quiet-state pack-order reuse without stale T0 membership
Independent packing plan experiment. Cache only immutable sealed/non-retired
slot order keyed by packState identity; recheck caller-specific T0 membership
and chosen indexes every time. Guard ambiguous duplicate sort keys with the
stock path. Exact measured order on rare and wide exclusions; no integration
or default claim before real graph runs and whole-pass memory accounting.
