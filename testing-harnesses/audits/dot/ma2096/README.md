# MA2096: signed Zstandard authority-list holdout

On DF81 `4074ce8`, compare a 64–2,048 piece exact parser reservation plus
digest batching at 256 pieces, both switchable within one binary.
An official zstd release supplies the bytes; the piece counts are forced
in otherwise valid native authority envelopes. This is not a claim
about their prevalence in ordinary published records. Warm, signed 4 KiB
reads alternate arm order over five pairs per width. The test checks all
900 measured responses byte for byte and all 18 expected hits per arm.

Five of five pairs allocated less at each changed width: 4.4%, 8.2%,
14.1%, and 23.5% at 64, 128, 256, and 1,024 pieces. The unchanged 16-piece
control allocated essentially the same. CPU direction varied; 128
pieces was slower in three pairs, so no speed claim. MA2095 qualifies
the conservative cutoff as an independent patch.

`run.sh` uses the audit workspace's pinned baseline, LR631 corpus
and LR651 helpers. `python3 summarize.py native.log` recalculates the
paired ratios. `summary.tsv` records stock-normalized medians and the
number of candidate wins per metric (out of five).
