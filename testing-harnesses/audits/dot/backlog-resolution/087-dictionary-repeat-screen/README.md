# DF76 dictionary repeat detection on real compressed members

**Disposition: held; no native default, no consolidation.** Independent comparison against DF135 owner revision `6a8f18084021014b79f5b379c56c77554baa746e`, engine blob `09f279f0e8ef237400e423185b922abaf96ff9e2`. Resolves the specific DF76 dictionary-aware repeat-screen hypothesis on a fresh compressed-member panel, complementary to unit 039 (DF102). This is not a claim that DF76's entire backlog is exhausted.

## Mechanism and experiment

The stock screen only sees repeats within a block. Cache a fixed-size hash table of eight-byte dictionary phrases at stride four; on a stock-screen rejection, check exact bytes and extend real matches until dictionary coverage reaches 1/16 of the block. Exact-byte checks ensure the screen only proposes parse work; the existing native LZRC coder, 1/16 record threshold, competing independent DEFLATE price and decoded SHA-256 remain unchanged. Both 4K and 16K table variants are preserved, as is the always-parse oracle.

Five actual ZeroS3 source revisions are sorted by hash, not date. Two disjoint filenames are training inputs, and three others are test inputs. This is a related-source holdout, not independent projects or temporal validation. The corpus uses native content-defined chunks compressed into exact Go gzip members and grouped into records around 128 KiB. The manually constructed 128 KiB dictionary uses training-source text and training gzip fragments only. Three actual APK archives supply unrelated sampled opaque controls; 12 seeded random blocks supply a true incompressibility control. Raw source and archive digests are preserved; APKs were treated solely as data. Every record from all five arms is decoded through native `decodePackPayloadD` with whole digest checking and exact byte comparison.

Dictionary economics include both native dictionary copies (175,216 bytes including record/index framing and copy prefix), not merely record payload. Fixed pack envelope is common to these one-pack prices. CPU is process CPU accumulated around encode, not a controlled machine-isolated repeated benchmark; independent compilation overlapped part of the study, so small timing differences are not conclusions.

| Panel | No dict total | Stock paid dict | Screen 4K / 16K paid dict | Always parse paid dict |
|---|---:|---:|---:|---:|
| Related held gzip (41 records, 6.10 MB) | 6,103,955 | 6,279,171 | 6,169,068 | 6,169,068 |
| Unrelated APK (24 records, 3.15 MB) | 1,585,848 | 1,760,738 | 1,760,738 | 1,759,698 |
| Random (12 records, 1.57 MB) | 1,574,016 | 1,749,232 | 1,749,232 | 1,749,232 |

The related corpus recovered 110,103 bytes from seven native records, exactly the oracle result, by allowing only eight extra blocks rather than 113. Encode CPU was 68 ms stock, 269/249 ms screened and 3.07 s oracle. This is a meaningful **conditional** 1.75% payload recovery on a pack already paying for a dictionary, not a net storage win versus no dictionary: the dictionary costs 175,216 bytes, leaving the new pack 65,113 bytes larger. In random controls, no extra parses and no storage change; screening added roughly 7–14 ms of CPU over 12 records. APKs show no screened saving; the always-parse result is only 1,040 bytes smaller than stock with a paid dictionary. No claimed CPU improvement on that noisy control.

## Actual native dictionary selection

A separate native call to `nativeDictSample` and `selectNativeDict` on 28 distinct records from the two training revisions confirms a second barrier: pure gzip members produce zero training samples and zero worth-first-block probes; a mixed panel with 8 KiB text prefixes on alternating records retains 14 training samples, but still zero accepted first-block probes. Both return no dictionary. Thus forcing a paid dictionary does not establish the native default's ability to exploit this opportunity. A sensible next experiment learns a compact repeat-oriented reference on real multi-project release archives and evaluates native dictionary selection and paid representation jointly. DF132's reference-backed alternative must be included as a control. No weakening of any verification.

## Reproduce

Use exact owner `zeros3.go` and `go.mod`, Go 1.27.0, both test files under `code/`, and the source/APK corpus whose filenames and SHA-256s are recorded in `raw/`. The source files are immutable repository revisions; APK corpus was acquired from official releases as documented in unit 077. Set `ZEROS3_DICT87_ROOT` to corpus parent containing `wholetrace47/corpus/` and `dex77-corpus/`.

```sh
go test -c -o /tmp/dict87.test zeros3.go zeros3_backlog_dictionary87_test.go zeros3_backlog_dictionary87_selection_test.go
GOMAXPROCS=2 /tmp/dict87.test -test.v -test.run '^TestBacklogDictionary87(Selection)?$'
```

Both focused tests passed. No production source change, no full qualification invoked, and no cumulative work.
