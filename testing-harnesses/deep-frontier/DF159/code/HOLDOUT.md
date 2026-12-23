# Held-out set, fixed before its fetch

Families: the rows `hold` of collections.tsv, chosen by name only: two sets of wheels, four text collections, one opaque control; `mix` is all of them in one store.
Engine: the commit that adds this file. Lab: `run.sh` (LAB_PROTECT=local), pin against new, two interleaved runs for CPU, one at a time.
Reported for `mix` and every family: byte-days of the whole store with its sets, its size at the end, pack and set bytes written, maintenance CPU, the CPU to read everything back.
Cases for `mix`: releases 3 days apart; 10 days apart; the last two releases kept; no sets; columns in 2+1 domains.
Expected: at least 15% fewer byte-days on `mix` with 3 and with 10 days; nothing worse than 3% anywhere; the last two cases within 1% of the pin.
Nothing is tuned after the first run. Every object is read back and deep-verified by the lab.
