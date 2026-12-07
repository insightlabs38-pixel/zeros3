# MA404: preserve exact top-k without sorting every scored candidate

Keep only the best configured rare and common scores, with exact ordering by score descending then node ascending. Visit and filter the same scores, with no approximate posting skips or policy changes. Existing same-key extras and share-adjusted coverage stay outside this selection.

Across three broad synthetic lanes (4,096 target fingerprints, 10,007 nodes), median rank fell from 3.88 to 1.83 ms, 2.04 to 1.38 ms and 6.19 to 3.07 ms; B/op fell 41.5%, 31.2% and 46.3%. Full candidate structs match the original. MA407 independently compared full native option graphs and counts; rank was a small part of their runtime, so there is no whole-optimizer speedup claim. Scope: MA395 rsIndex.rank. Reproduce on the selected MA411 overlay with the attached tests: go test -run '^TestMA404' -bench '^BenchmarkMA404' -count=3 -benchtime=150ms.
