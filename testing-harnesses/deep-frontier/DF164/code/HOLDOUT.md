# DF164 hold-out, fixed before its stores were built or read
Engine: commit 3a0f4847 (zeros3.go a3cf2a2b); control: the pin 0ab0dc7f. Fixtures are built by the pin's lab binary for both.
Data: `corpora.tsv`, set `hold` (lightningcss, typescript, ph icons, lxml wheels). Development used set `dev` only.
Stores: `cdc` (chunk lists), `auth` (the serving optimizer's default), `strong` (nested: depth 4, canonical, executables).
Links (round trip ms / Mbit): 20/1000, 80/100, 2/1000. Arms interleaved per round: base, new, new again (A/A). Seeds 11 to 13.
Expected, new against base:
1. `auth` and `strong`: fewer round trips and GETs for every operation; mean time of 4 KiB to whole reads down 10-60% at 20 and 80 ms.
2. Bytes: whole and 1 MiB reads no more than base; 4 KiB reads may take up to 40 KB more where small envelopes are read whole.
3. `cdc`: time and bytes within A/A or 5%; up to 30% more GETs on fragmented whole reads (gaps are no longer bridged for free).
4. 2/1000: no operation slower than A/A.
5. Load (4 clients, one trace, warm and cold mixed): fewer GETs, 4 KiB p99 lower, no more bytes.
