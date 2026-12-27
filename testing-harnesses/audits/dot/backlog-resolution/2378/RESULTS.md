# Actual native causal append-only sparse history
DF231 native build/panel0. Actual chronological source-only enrollment first11,404→20,800 slots (44 Zitney solver matrices plus explicit-zero states); no union file read. One atomic native FileTree generation per version, exact source/reconstructed original state, original first/final retained/reopened, all44 full/incremental transfers and independent recipient roots. Ordinary native GC/repack and deep proof.

| Native representation | Independent active (2361) | Offline stable union (2361) | Causal pages (2378) |
|---|---:|---:|---:|
| Initial wire |79,628|95,537|73,119|
| Subsequent wire |2,677,057|1,745,331|1,651,222|
| Retained allocation |7,299,072|4,009,984|4,018,176|
| Pack bytes |7,013,529|3,730,895|3,735,583|
| Data page changes |445|818|674|
| Directory page changes |not separate|1 initial file|23|

Causal storage −44.95% vs independent; comparable to offline stable (+0.2%). Subsequent wire −38.3% vs independent, −5.4% vs offline. Causal88 selected queries consumed522,223 logical payload bytes vs offline259,616; full cold causal coordinate directories 13,593,648 bytes across88 queries, not charged in offline selected payload metric. Both layouts require a directory reuse/routing policy for cold selection. Local elapsed4.17s includes additional per-version directory parsing and verification and is not a matched runtime comparison against2361. No native sparse format/default. 2390 explores page summaries/postings to avoid whole cold coordinates while maintaining exact query bytes.
