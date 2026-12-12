# MA2378: canceled pipelined ranges under both prefetch plans

Follow up the MA2374 complete 5 MiB range with normal early and late client return (read exact first 128 KiB, or all but last 128 KiB, then close). Check signed status, exact received prefix, and that both asynchronous prefetch and the settings-defined pipeline count settle. Compare backend GET counts and bytes with a complete-reader control. HTTP cancellation may produce scheduling variation. The result can rule out unbounded extra work; do not infer WAN latency or rely on an uncanceled result alone. Pending.

## Result

72 normal/early/late outcomes matched the intended status and exact received bytes; the stream and outstanding prefetch counts settled. On both early (128 KiB consumed) and late abandonment, same backend bytes in all arms: 753,664 nginx and 1,425,408 zstd for these fixtures. Zstd consistently used two candidate GETs instead of three; nginx tied at two. Early abandonment still left substantial prefetched bytes in both versions: this is a bounded parity/GET result, not a cancellation-aware transfer reduction.
