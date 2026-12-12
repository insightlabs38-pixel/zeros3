# MA2378: canceled pipelined ranges under both prefetch plans

Follow up the MA2374 complete 5 MiB range with normal early and late client return (read exact first 128 KiB, or all but last 128 KiB, then close). Check signed status, exact received prefix, and that both asynchronous prefetch and the settings-defined pipeline count settle. Compare backend GET counts and bytes with a complete-reader control. HTTP cancellation may produce scheduling variation. The result can rule out unbounded extra work; do not infer WAN latency or rely on an uncanceled result alone. Pending.
