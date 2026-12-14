# MA3143 — retain donors only until their last possible reader

Exact DF95/96 owner; independent of MA3141's release binder.
A cap forces extra retrieval on some many-use traces (MA3133). This
alternative does not impose a byte cap. It counts authoritative
requested ordinals, avoids storing single-use donor bytes, retains
repeat sources when still useful and removes them at their last use.
Partial failed pack work may leave a later claim conservatively live.

Across 192 model events per ordinary and race phase, each candidate
uses the same lookups as stock. The 64-singleton arm retains zero bytes
in the donor cache; repeated and mixed arms retain about 263 KB at peak
and use eight donor loads each. These are retained slice capacities
in the fixture, not heap/RSS or real network performance. Existing
signed repair, targeted recode, scrub resume and publication-cut
controls pass both modes. No default change yet: MA3155 measures
actual repeated and disjoint signed donor transfers and retained bytes.
