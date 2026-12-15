# MA3876: remove live CAR index sort copies only with proven ownership
Compare generic sort and caller-owned scratch independently. Stable
tie ordering is unobservable only because ties are exactly equal
in every emitted index field (hash code group, digest bytes and
offset); check explicit duplicate ties and mixed multihash widths.
Both production index builders own the freshly assembled records and
do not need their old order after the call. Retain the historical
nonmutating behavior for any other helper caller. Compare exact both
index codecs, public inputs and proof of no caller mutation in the
copy-preserving arm. No sparse fences, warming, or layout change.
