# 1862: independently bind window delta price to native selected input

1841 actual unmodified DF211 reference demonstrated stale cached scalar 10,893,340 vs fresh price 25,489 bytes (recompressed), causing CDC instead of admitted delta; current-storage stale 11,525,760 vs fresh33,890 bytes. Selected base eligibility differs, both are actual native construction, no cache injection.

Keep scope to the native windowed legacy cache. Target remains outer key, additional base digest, window/segment geometry, codec toggles, depth, pin and pricing mode distinguish candidate prices; existing stale flag always bypasses cache. The cache is still plan/apply scoped; do not persist or treat price as a proof. Existing exact final publication proof unchanged. Test actual >33 MiB versions in both pricing modes, changed eligibility with and without stale flag, unchanged-base repeat and exact fresh comparison, deep verification. No cumulative or numeric cache changes.
