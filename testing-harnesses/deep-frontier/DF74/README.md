# DF74 · Packed DEFLATE codec execution

**Baseline:** `research/next` 7f46a23d (DF71_DF72_INTEGRATED). **Change:** section 4b of `zeros3.go` (the in-memory inflater every
DEFLATE pack record, restartable block, preset record and XD delta frame uses). No format, codec, encoder or acceptance change.

## Cost model (incumbent, DF72-compressed stores: GOROOT source, 4 edited versions, 2 MiB objects; 53k records)
- Inflate 2.3–2.7 ns per logical byte against SHA-256 0.75 ns/B; compress/flate 4–6.8 ns/B. Whole/range GET CPU on a compressed
  store is ~47% inflate. A dynamic block costs **~7 µs** of header decode and table build before its first symbol (18% of all decode
  time; most of a small preset record: codec 4 records average 580 B). Small records (≤ 4 KiB) also never reached the fast loop,
  whose 266-byte output margin they are shorter than.
- Encoder: records > 4 KiB use compress/flate 6 (go1.27 fast L6), ≤ 4 KiB the engine's pdEncoder (DF44). Encoding is ~10–15 ns/B.

## What changed (literature: RFC 1951 §3.2; libdeflate `deflate_decompress.c`/`decompress_template.h`; zlib `algorithm.txt`; book §9.1, §10)
- **Entries carry consumed bits including extra bits** and the codeword length (libdeflate layout): a length/distance is one mask
  and shift; the next literal/length entry is loaded before a match is copied, overlapping the copy with the load→shift chain.
- **Table build by doubling** over symbols sorted by length (one store per code + memmove), second-level tables sized to their codes,
  code-length counts gathered while reading the lengths, precode loop with its bit state in registers: **~7 → 2.5 µs per block**.
- **Fast loop in its own function** (`infFast`) with an 11-bit primary table; 16-byte match steps for distance ≥ 8; matches wholly
  inside a preset dictionary copied as words instead of `memmove` calls.
- **Small outputs (≤ 8 KiB)** decode in pooled scratch with the loop's margin from a zero-padded input copy, then copy out.
  Padding bits count as past the end; limits are checked explicitly because scratch is longer than the limit.

## Evidence (same host, interleaved arms, A/A within 2%; raw/)
| min ns per logical byte (11 rounds) | DF19 decoder | DF74 | |
|---|---:|---:|---:|
| inflate, src / vers (all DEFLATE records, 16k each) | 2.63 / 2.29 | 2.13 / 1.79 | −19% / −22% |
| inflate, big 2 MiB objects / json (held-out) / ELF (held-out) | 1.67 / 1.47 / 3.30 | 1.42 / 1.27 / 2.60 | −15% / −13% / −21% |
| inflate, records ≤ 4 KiB: src / vers / json | 6.36 / 6.57 / 4.81 | 3.64 / 3.79 / 2.61 | −43% / −42% / −46% |
| verified record read (inflate + SHA-256), src / big / json | 3.42 / 2.44 / 2.19 | 2.73 / 2.21 / 2.02 | −20% / −9% / −8% |

End-to-end warm GETs (store API, baseline vs candidate binaries, 3 interleaved rounds, medians): 4 KiB ranges src p50 60.8 → 49.7 µs,
CPU −15%; json 16.0 → 11.5 µs, CPU −14%; big 438 → 408 µs; **authenticated spans** of 16 KiB restartable blocks (codec 2, pack
dictionary) 64.1 → 50.3 µs, p99 300 → 243 µs, CPU −19%. Whole objects src p50 25.4 → 21.3 µs, json 19.6 → 17.2 µs. Pooled decoder
state is 29 KiB (was 57 KiB) per pooled instance.
After the change a src range GET is `infFast` 56%, SHA-256 19%, table build 4%.

## Correctness
- Same decision and bytes as the DF19 decoder (kept as `zeros3_df74_df19ref_test.go`) and compress/flate: every record of 8 stores
  (59k records; held-out py, JSON, ELF, logs/docs never used for tuning), exact/short/long lengths, bounded limits, 40 bit-flips and
  truncations per sample at levels 0/1/2/5/6/9/Huffman-only with and without dictionaries; table builds against DF19's on 3,000
  random complete/incomplete codes over all 2^15 inputs; `FuzzDF74Inflate` 2.46M differential executions; DF19 tests; race on
  concurrent small/large decodes (pooled scratch ownership).
- Focused families (DF19/74/45, B5 restartable records, DF44 preset, DF23/29 codecs, DF35/46/47/51/52/62/64/70/71/72, XDelta, Pack,
  Repack, Verify, Layout): 199 pass, 40 env-gated skips, 0 fail (raw/focus.txt). Producer identity and source map regenerated.

## Negative results (raw/negatives.txt, raw/encoder-sweep.txt)
- Two-literal compound entries: only 7–17% of primary entries pair on this data; the table pass costs more than it saves.
- 4-way interleaved sort, 10-bit primary table, stride stores for distances 1–7 (as DF36), fewer live registers: neutral or worse.
- Encoder: flate-6 stays. pdEncoder at equal bytes costs +30% CPU; its −1.6..−3% bytes cost +57–72% (+40% with a 15-bit hash);
  its time is chain-walk latency. Level 9 −3% bytes for ×4.4 CPU; level 5 +1.5% bytes for −12%. Coder output decodes alike.
  Maintenance compressors are already pooled per worker (`stageCompressors`); other representations' flate writer pools were left alone.

## Limits
The loop is now bound by the per-literal load → variable-shift chain (~4.5 cycles per output byte on src at 2.1 GHz). A GOAMD64=v3 build
(SHRX) is a further −8% on src, a build setting left unchanged. SHA-256 stays per record (integrity). XD delta frames get the same
decoder (correctness covered by the XDelta family) but were not benchmarked.
