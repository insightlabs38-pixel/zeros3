# MA91: Parquet physical metadata and PageHeader reads

1. Verify configured header and chunk limits against ordinary physical producer files, and check when construction allocates initially. Move limits ahead of unnecessary parsing where it preserves healthy exact behavior and error class.
2. Test exact checked metadata, callback/header ownership and Thrift limits. Compare normalized reader cursor reuse, different initial read sizes, and limited adaptive probes on native narrow, wide, optional-index and real long-statistics sources. Track request count and read byte estimates, not just warmed CPU.
3. Keep warm-reader, fragment fallback and parser proof costs distinct. Preserve full original recipes and signed ranges. A no-wire-change default must not adopt an untested source-consistency shortcut.
4. Record negative results and continue LR54 before MA92 begins at DF40 line 128211 (physical page records and codec layouts).
