# Held-out set, fixed before its fetch

Families: the rows `hold` of collections.tsv, chosen by name only, none used in this part's development. Mixes, arrivals and ages: mixes-hold.txt, with a lifetime
draw (LAB_SEED=h1, h2) not used before. `kept` deletes nothing: the control.
Engine: the commit that adds this file against the pin d1a28c22. Lab: `mix.sh`, one run at a time, order base/new/new/base; `ages` and `entropy` with both draws.
Once more with the optimizer (LAB_OPT=1) for `ages`. Reads: TestDF168Ranges on kept stores of `ages` and `entropy`.
Reported for every mix: byte-days of the store, dead bytes held and their mean delay, size at the end, peak, bytes written, maintenance CPU.
Expected: maintenance CPU at least 15% lower on `ages` and `entropy`, mean delay at least 20% shorter there, byte-days not above the pin by more than 1% on any mix,
bytes written at most 15% higher on `ages` and 30% on `entropy`; `kept` within 1% in bytes. Nothing is tuned after the first run.
