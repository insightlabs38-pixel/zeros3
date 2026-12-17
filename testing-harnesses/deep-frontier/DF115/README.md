# DF115: exact Brotli/LZ4 replay and hard-codec execution

Owner df115-0ebcaca7162a (odd integrator; partner DF116 construction/admission). Baseline research/next 19eb389c
(DF114_COMPLETE). Corpora: dev d-blogs (6 authentic hub-stats commits) rewritten as labeled g-blogs-{pa,polars,duck}-
{brotli,lz4}; held-out h-issues (named in STATE before fetching) rewritten as hg-issues-pa-{brotli,lz4}. Lab: code/
(tag df115lab, copy *.go.txt to the root; the Brotli program lab also needs code/brotli-labtap.txt applied).

A. Cost map (archive tier: hard codecs replay only under `migrate -hard-codecs`; native default never selects them).
Support: pyarrow Brotli (q8 default, q5) and LZ4_RAW from pyarrow, polars and DuckDB reproduce exactly; polars and
DuckDB Brotli are outside the ported q5-9 encoder (every chunk falls back opaque). Cold 4 KiB read of a Brotli page
re-encodes the whole page: g-blogs p50 16 ms, held-out 36-45 ms, 10.8 MB allocated per read; 75% of CPU is the
match search (findLongestMatch), 9% meta-block writing (raw/lab/profile-*). LZ4: 4-12 ms, 40% predictor replay,
20% page plaintext/dictionary rebuild, rest GC. Every read fetches the page's whole plaintext (0.6-1.0 MB).

B. Brotli decision programs (raw/lab/brotli-program-*). The pages are one meta-block, so no restart without the
full command stream. An explicit program (commands as uvarints, DEFLATE-9) costs 0.58-0.76 of the compressed page and
replays 5.6-10.5x faster (search skipped; output byte-identical on every multi-KiB page). Across versions (146 page
pairs, xd deltas): plaintext 2.55 MB (what the re-encode recipe stores), raw compressed 3.33 MB, plaintext+program
4.34 MB; per page the program beats raw on 76/146 pairs (min(program, raw) 2.15 MB). So a program is a read-hot
per-page option between raw and re-encode, not a default; it needs a per-page read-demand price (DF116) and a
program component; not adopted here.
LZ4 restart (raw/lab/lz4-*): a fresh-table warm-up joins the producer only after 110-171 KiB (p50), so table-free
restart is not cheap. The minimal exact state is far smaller than F39's 16 KiB table: only entries older than the
anchor that a later lookup accepts matter (absent entries read as position 0, rejected by the window check past
64 KiB). Measured 205-860 B per checkpoint (p50), 0.6-2.2% of compressed bytes at 128 KiB spacing; all 2869
restarts reproduced the producer's sequences exactly (TestDF115LZ4State). Not adopted: on a held-out cold 4 KiB
read the replay is 36% of CPU, page prep 34% (predicted dictionary rebuild 27%), GC 18% (raw/lab/profile-heldout-
lz4-4k.txt), so checkpoints bound first-sight gains near a third, need a fenced recipe flag and a new store feature,
and the memo below already removes the replay from repeat reads. The limiting cost of a cold LZ4 page read after
checkpoints would be the dictionary/plaintext rebuild, not the codec. SST LZ4/LZ4HC blocks are small: in-tree
RocksDB fixtures read 4 KiB in 70-138 us p50 (raw/lab/sst-4k.txt); neither memo nor restart is warranted there.

C. Adopted: hard-page memo (zeros3.go repPQdecodeRangeMemo / repPQpageMemo). A partial read of a Brotli/LZ4 page
admits the rebuilt page to the store's read cache (96 MiB, derived entry keyed by representation digest + page);
later reads of that page copy it. Whole reads never admit (no F39-style regression on sequential whole reads).
Interleaved A/B, each run a fresh process, every read byte-exact (raw/lab/memo-ab.txt), serial 4 KiB over a file:
g-blogs Brotli 3.53-3.73 s -> 0.21-0.23 s, LZ4 0.83 -> 0.05 s, DuckDB LZ4 1.83-1.90 -> 0.05-0.06 s; held-out Brotli
7.09-7.46 -> 0.34-0.38 s, LZ4 2.83-3.02 -> 0.10-0.11 s. 48 random 4 KiB reads per file: held-out Brotli p50 36-45 ms
-> 27-35 us (p90 = first sight of a page, unchanged), LZ4 9-12 ms -> 29-32 us. Whole reads unchanged within noise.

D. Tests: TestDF115PageMemo (admission rule, key binding, wrong-size entry ignored, eviction at 1 KiB budget, 8
concurrent readers, 1 and 4 replay workers), TestAuthorityDF115HardPageMemo (archive migration, serial and concurrent
ranged reads hit the memo, reclaim, reopen, verify). Focused regression subset PASS (raw/regress-focused.txt);
targeted race on both memo tests PASS (raw/race-memo.txt). No persistent format change; read path only (producer
sums unchanged). For DF116: hard-page planner prices (splFixed/spliceTouch, Brotli 0.05 us/B) still charge a full
replay per read; with the memo a repeated partial read of a page is a copy, first sight is unchanged.
