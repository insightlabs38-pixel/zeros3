# MA954: signed ZIP range cap cuts reads of actual local pack files

Applied only the independently qualified MA949 cap. Pinned public Git and libarchive release bytes in two archive shapes. The test verifies every canonical piece is in a local pack, clears the engine's verified chunk cache before each timed request, and counts bytes returned by local pack file ReadAt, separate from canonical requests. Keep the OS page cache and typed ZIP metadata warm. Four exact whole native replays and all 480 timed signed partial responses passed, including 206 headers.

| Wide fixture lane | Pack bytes per request (median) | Pack ReadAt calls per request | Paired wall ratio |
|---|---:|---:|---:|
| stored-early | 8,412,844 → 16,772 | 129 → 1 | 0.027 |
| stored-middle | 3,017,816 → 67,754 | 47 → 1 | 0.082 |
| header-to-stored | 8,412,844 → 16,772 | 129 → 1 | 0.034 |
| deflate | 205,889 → 205,889 | 5 → 5 | 1.060 |
| raw-directory | 0 → 0 | 0 → 0 | 0.847 |
| tiny-stored | 4,476 → 4,476 | 1 → 1 | 0.875 |

On the wide early 4 KiB read, local pack calls fell 129→1 and returned bytes fell 99.8%; the middle case returned 97.8% fewer bytes. Header crossing got the same benefit. Canonical demand fell to 4,096 bytes for single STORED reads and 4,073 for the header crossing. Raw directory, tiny STORED and DEFLATE controls did not change local pack byte or call counts; the narrower fixture remained a scope control. These are calls and bytes delivered by the filesystem, not device-sector reads, WAN traffic or disk-cold latency.

Two early receipts are retained explicitly: run-level counters did not cover individual record preads, and after instrumenting pack files a warm chunk-cache seed could suppress all real reads in one arm. Neither was used for the ratios above.
