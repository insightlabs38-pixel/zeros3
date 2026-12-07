# MA510: select the short-only writer after forward testing
**EFFECTIVE on bounded partial reads.** Add only MA505's exact ≤64 KiB short writer to selected MA503. Old shared MA497/MA501 is not used. The ordinary writer and startup are byte-identical to their old definitions. Short capacity is not an early publish: cancellation, 256 KiB piece boundaries, startup failure before first byte, exact/SHA/length behavior and all wire fields remain unchanged.

Mirrored passes exercised 15,360 exact physical 4 KiB reads on five authentic shapes; same input, recipe and representation digests. As an incremental paired comparison vs selected scaled producer MA503, per-read allocated bytes:
- 16 plain 368,324 → 110,280 B (−70.1%), CPU −29.9%/−48.6%.
- 128 plain 479,143 → 221,110 B (−53.9%); 128 Zstd 981,918 → 723,883 B (−26.3%).
- 561 plain 973,202 → 715,175 B (−26.5%); one CPU pair +2.2%, one −18.9%. No universal latency inference. The large/whole independent controls in MA505 used the original writer and held full-read allocation flat.

Combined exact proof includes 17 recipe hashes, producer identity, nine source-mode streams, RocksDB-Zstd/LZ4, writer/cancel/terminal and normal/race Parquet. The first build attempt hit a disposable local cache error; regenerated dependency reuse and exact same candidate source were tested normally without changing tests or acceptance. See [raw](raw) and [reproduce](../RECENT_DF50.md). This is the audit overlay only. No upstream write or new external dependency.
