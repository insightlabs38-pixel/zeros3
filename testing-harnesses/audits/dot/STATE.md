# ZeroS3 Dot research state

- MA54 closed EFFECTIVE, 2026-12-05T09:58:35Z. Duplicate-heavy native full build 78.12 to 26.79 ms and prune-refresh 112.49 to 24.54 ms in independent pairs. Selected large staged compaction 49.99 to 26.83 ms at 256,000 postings with 6.12 MB/op unchanged, exact catalog/run bytes and guard outcomes. Binary suffix digest reuse retained; other candidates preserved separately.
- Audited closed DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43 rows 87371–88048. Latest upstream observed fa57fbe5ea07013ee4e0b216cb113196bd9cc0ed. Separate tried patches and selected/composed validation live only on audit/dot.
- Next LR36: exact bounded immutable run compaction and memory/locality, including recent complete primary research and real file-compaction experiments. See MA54/NEXT.md. No lease claimed.
