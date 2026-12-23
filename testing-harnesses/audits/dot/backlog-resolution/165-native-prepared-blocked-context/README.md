# 165: Native prepared DEFLATE for context-present 4/8KiB restart blocks

F15-I017/DF44, independent narrow implementation on DF139 owner 8c8941471b643db3f833a6246fb3f0795041c396, engine 93e4d6b121baf1c85a95bea369802a5ec3e09c7c. Unit162 measured prepared dictionary index reuse on actual native blocks. Use the existing immutable pack-local prepared DEFLATE context and each worker's private pdEncoder in encodeBlocked only when the existing prepared encoder is enabled, a context exists, and restart blocks are at most 8KiB. Raw blocks, block SHA, stored-length and total savings rules, framing and decoder unchanged. Context-free or larger blocks retain the existing Go flate path. No format or options introduced.

Final actual native paired verification using existing pdSmallRecords control, fresh 64×64KiB source/CLDR numbers/ELF per family, both distinct legacy/COVER contexts and 4/8/16/32KiB restarts. Three rotating pairs per lane; actual pack bytes include both repair copies.

| Holdout / context | 4K CPU old→new ms | 4K bytes | 8K CPU old→new ms | 8K bytes |
|---|---:|---:|---:|---:|
| Source / legacy | 1099→213 | -2.59% | 491→183 | -2.51% |
| Source / COVER | 638→234 | -2.43% | 250→156 | -2.35% |
| JSON / legacy | 250→65 | -3.34% | 143→78 | -2.89% |
| JSON / COVER | 230→75 | -0.97% | 90→42 | -0.52% |
| ELF / legacy | 578→144 | -2.56% | 357→163 | -2.47% |
| ELF / COVER | 562→158 | -2.12% | 322→180 | -2.11% |

All admitted cases produced byte counts identical to the independently tested unit162 prepared implementation. Native paired CPU reductions 63–81% and 38–63% for 4/8KiB, respectively (original exploratory panel -33–71%/-36–59%, so report ranges indicate host noise). Existing 16/32KiB controls have byte-identical outputs; timing varies because these controls use exactly the same algorithm. Actual mixed compressible/raw records and final partial blocks verify exact content for four restart sizes and both context/no-context; nonadmitted controls byte-identical. Actual native stagePack with 128 distinct source records, one worker and two workers yields exact same native pack 2,804,057 B, SHA-256 49411f32ca22631950478eeb44ed99436f0f024e68eaea160f7094ed467119dd, then published into each owned temporary store and reopened for exact sampled reads.

Go 1.27 reproduction: ZEROS3_LZRC131_ROOT to pinned corpus layout, GOMAXPROCS=2; TestBacklogBlocked165 and TestBacklogBlocked165Controls (code files). Existing source-map and producer sum generator used. Independent patch replay blob 581437f8b7f005ad468ef66e86927941d3ba6e23. No blanket gate, no cumulative integration.

Accepted independently: final compiled producer identity PASS, ordinary all 144 paired packs plus native controls PASS, strict retire-all native controls PASS, focused two-worker race controls PASS. The race covers actual worker staging, raw/partial blocks and reopen, not the entire performance panel. Source and patch replay are byte-identical.
