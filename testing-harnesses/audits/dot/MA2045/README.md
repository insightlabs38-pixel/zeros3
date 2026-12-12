# MA2045: bounded reopen eviction on top of the combined portfolio
This is an incremental patch over MA2036 engine
`1953d847c71629f22ccccf0913e07c5709e136af`, not stock DF80/DF81.
The resulting source blob is `b2651a28c4060abc865ac3f9379a52f5fb334703`.
Reproducing from stock requires MA2036 first; the script does both.

Combines the verified tracked-file recency and write-path changes
with MA2040's bounded prior-process directory eviction. Ordinary
cache files, validation, charging, exact paths and producer option
digests unchanged. Scope is affected cache paths, not a new
whole-repository qualification of the previous ten patches.

11 focused tests, 10 race checks, both Linux builds. Includes exact
cache page files, reopen readback, tracked-victim order, multi-batch
untracked order, failed-removal charging and concurrent bounds.
MA2044's signed over-budget startup fixture supplies the underlying
patch's performance evidence. No experimental format or gate.
