# F56 Content-aware build artifacts and reproducible environments

**Verdict: limited.** Decoded views of gzip objects (patches 0001+0002) are exact and cheap where a store already
holds the canonical form: unpacking pulls 5-10x faster, file reads p50 2-8 ms, and incremental pulls of rebuilt layers
fetch 0.01-0.15x of the blob bytes (DiffID proven). They do not fix retention: on the held-out families the balanced
`-canonical` pass saves nothing on 3 of 3 (planner declines h-base; layers over the 256 MiB inflate limit), and an
incremental pull with mostly new files sends 1.9x the blob because missing ranges go out uncompressed.
Not ready for production as is. Pin: research/next d1a28c22c (engine ca04c184); research/next has since moved to
11517b73b, where 0001's source-map hunk conflicts (regenerate map and producer digest; code hunks not rechecked there).

**Identities kept apart.** Blob digest = stored object bytes (GET unchanged, re-encoding never served under it);
DiffID = `X-Zeros3-Decoded-Sha256` of the decoded view, proven by the client hash; files = tar index entries with
sha256; cache action identity and runtime claims are out (no execution; tar+zstd answered 415, bytes unchanged).
**Built** (patches/ = e5c269dcc, 08fd9ff25 on the pin; tests zeros3_f56_test.go): `GET /_zeros3/v1/decoded?bucket=&key=[&index=tar|skeleton]`,
Range over decoded bytes. Body form serves the B8 plaintext record; inflate form streams with CRC/ISIZE/one-member
checks and stops short on mismatch. 0002: own DEFLATE decoder with block-start seek points (1 MiB, LRU 64 MiB), kept
index + skeleton (64 MiB), index sent gzip-encoded. No format change; old binaries read the same stores.

**Held-out results** (FROZEN.md before fetch; one host, loopback, warm medians; MB; candidate binary for reads)
| family | settled / canon / archive store | pull gz vs decoded, wall s (srv CPU) | files p50/p95 ms | inc pull vs gz MB |
|---|---|---|---|---|
| h-base Azure Linux 4 weekly | 110.8 / 110.8 / **34.1** | pin 0.74 (0.05) vs 0.80 (0.79); archive 2.51 (6.3) vs **0.27** (0.54) | pin 6.8/59; arch 1.8/9 | **4.9** vs 33.1 |
| h-cli azure-cli 3 | 453.8 / 453.8 / 397.8 | pin 3.73 vs 4.25; archive 6.02 vs 3.96 | pin 7.7/630 | **293.5 vs 154.4** |
| h-mc gh module caches 4 | 634.4 / 634.4 / 634.4 | pin 3.20 vs 3.12; archive 2.88 vs 3.03 | pin 6.6/544 | **2.4** vs 234.2 |
| dev-rt dotnet 4 | 239.6 / **86.3** / 81.7 | pin 1.86 vs 2.11; canon 5.88 (14.1) vs **1.16** (1.5) | canon 2.4/57 | 78.6 vs 79.2 |
| dev-mc node_exporter 4 | 208.6 / 208.6 / 118.5 | archive 6.39 (14.8) vs **0.66** (1.5) | arch 3.1/8 | 0.6 vs 37.2; 127.0 vs 114.7 |
Hypotheses: H1 (canonical store: decoded <=1/3 wall, <=1/5 CPU, wire <=2.6x) pass on dev-rt, dev-mc, h-base; CDC
stores within 0.91-1.14x but the server now pays the inflate CPU. H2 p50 <=10 ms pass everywhere; p95 up to 630 ms
is the first seek build of a cold layer. H3 pass h-base (0.15x), h-mc (0.01x); **fail h-cli** (1.90x; 58% of bytes
repeat, gzip -1 model 0.59x). H4 serving default never chose a canonical form (pass); offline canonical <=0.6x
**fails on all three held-out** (archive profile 0.31x on h-base only). Inc pull wall is worse than gz on CDC stores
(h-mc 11.4 vs 3.6 s: a cold 30,746-entry index costs ~13 s server CPU) and better on the archive store (0.36 vs 2.47 s).
Controls: c-zstd 415 on view, index and skeleton, object bytes identical, gzip neighbour decodes to its DiffID;
c-cross (unrelated image held) 78.0 vs 33.1 MB: a client must compare missing bytes from the index with the blob size.
Models (labelled, raw/soci, raw/*/incpull): SOCI 4 MiB spans fetch 42-73 MB compressed for 6-39 MB of files (ztoc
0.6-8.2 MB); per-file gzip -6 (eStargz/zstd:chunked-like, other digests) would send 1.4-1.5 MB on h-mc, 86 MB on h-cli.

**Checks** (focused only; no DF fast/authority gate, broad race or historical selectors; raw/checks/focused.txt):
go vet clean; `-race -run ^TestF56` ok (414 s); TestF56*, FuzzF56Inflate (+150 s fuzzing), TestDF45ProducerIdentity,
tag-free TestB8*, TestDF107*, TestDF163* pass; 0001 alone passes its tests; toc_check PASS on both; `git am` replay
on d1a28c22c gives tree 15929bef2. Measured binary = c2087ec70 (same code, stale generated producer constant).
**Rejected / limits:** archive arm decoded pulls of delta-coded layers (dev-rt 9.9 s) reconstruct before inflate;
canonical analysis refuses gzip with >256 MiB plaintext (h-cli layer1, all h-mc); the balanced planner prices canonical
reads at compressed-read cost and so declines h-base; `replicate -authority-closure` did not carry the canonical closure.
**Path to production:** compress missing ranges (gzip -1 model 0.51-0.63x), client fallback rule, persist seek points
and index, streaming canonical analysis past 256 MiB, planner pricing of decoded reads. Files: FROZEN.md, STATE.md,
IDEAS.md, code/ (family.sh, controls.sh, f56panel, census and models), patches/, raw/{dev,heldout,controls,soci,checks}.
