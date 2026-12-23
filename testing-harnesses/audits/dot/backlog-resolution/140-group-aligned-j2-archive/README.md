# D44-I4 / DF40: compatible group-aligned exact J2 journal data compression
Independent exact unmodified DF139 owner 8c8941471b643db3f833a6246fb3f0795041c396 / engine blob 93e4d6b121baf1c85a95bea369802a5ec3e09c7c. Native current v1 seal explicitly refuses opt-in J2; unit136 showed large J2 allocated journal share. This independent prototype starts from real ordinary native J2 stores, 3,000 distinct small keys of actual pinned CLDR/CRD-derived bytes, sequential or sixteen concurrent native clients. Close, reopen, verify native data; read the actual physical grouped journal. Validate every existing native complete group and sequence before selecting block boundaries, never rewrite or discard the original journal.

Group-aligned block sizes 16/64/128KiB. Each block stored in actual verified native static/numeric/deflate pack, with explicit reconstructed native log header and ordered group-span SHA/length/count directory. Decode all stored native pack records and reconstruct exact original J2 bytes, then run existing native scanJournalGroups again and independently hash every native logical frame's sequence/type/payload digest, plus 32 exact selected compressed block reads.

| Actual J2 log | Raw bytes | Whole DEFLATE reference | 16KiB group chunks | 64KiB | 128KiB |
|---|---:|---:|---:|---:|---:|
| Sequential, 3,001 groups | 1,404,260 | 459,206 | 467,403 | 433,536 | 427,439 |
| 16 clients, 872 groups | 1,131,748 | 338,449 | 349,227 | 319,391 | 313,382 |

Totals include actual verified pack and directory. At 64KiB saves 69.1% / 71.8%, 128KiB saves 69.6% / 72.3%. Native grouped ingest under concurrent workload reduces raw bytes by 19.4% and wall 56→35ms (single controlled local run, timing not universal). 64KiB selected 32-block encoded corpus reads ~632/567KB, 128KiB about twice that with only ~6–7KB smaller total. Native grouped compression/proof CPU ~119–144ms per entire journal plus exact replay. Strong local economics, not a native seal format, current whole-store space or restart claim.

Resolution: plausible J2-compatible separately authenticated group-span seal design that preserves exact existing chained frame bytes and independent proof. Need native Journal reader semantics, absolute offsets/checkpoint cut mapping, group-boundary rollover, durable publication/punch ordering, old build refusal, and process-cut/restart/retention qualification. Do not apply current v1 seal to J2 or loosen its recovery rules. Preserve exact standalone implementation and evidence. No production patch or cumulative work.
