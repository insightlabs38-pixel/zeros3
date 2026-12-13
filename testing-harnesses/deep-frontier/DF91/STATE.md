# DF91 state

- Owner token: df91-043c09000b61
- Role: single owner (authority record storage and physical metadata frontier).
- Pin: research/next 690e79c4d9efcb166cc3f7a03fb5f9cc4a39c1bd (DF89_COMPLETE DF90_COMPLETE DF89_DF90_INTEGRATED; leases released; fast PASS and authority PASS on integrated tree f040c7f5).
- Lease: active, expires 2026-12-13T10:48:53Z.
- Status: active. Checkpoint: lab (code/zeros3_df91lab_test.go.txt) and first cost map at 2k/50k pin records: loose 4.2-4.6 KB allocated per ~89 B record, publish p50 273-516 us; grouped 108-133 B/record, publish p50 79-96 us, warm hit 1.0-1.4 us vs 6.9-8.8 us; grouped negative lookups 2x hits (legacy probe); grouped index ~106 B/record heap. Grouped default blocked by 11 existing legacy-layout tests (B9) -> needs explicit approval.
- Remaining: literature; lifecycle cost map (loose vs grouped, native and retired); grouped layout/codec/publication; index/lookup/refresh; reclamation/compaction/pricing; frontier and tests; freeze; focused regression; validate.sh fast and authority; README/IDEAS; DF91_COMPLETE.
