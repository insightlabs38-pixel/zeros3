# MA3686: qualified standalone projected capacity reservation

Clean DF104/105 patch includes the exact selector and pinned
row projection with MA3670's bounded pre-size, not the memo,
write/apply or reclaimed-digest changes. The optional
count-only pass sizes no-cutoff results; the primary view
still validates and constructs all rows. Journal format and
the published result are unchanged.

Default and disabled namespace page cache each matched 279
persisted and 62 overlay archive keys in both normal and
race, with stock scope/order/cutoff/counts and an unchanged
journal. Ten normal and nine race groups, producer attestation,
Linux amd64/arm64, and exact forward and inverse application
passed. MA3688 independently measures repeated page reads
and allocation on a larger real history; correctness here
does not prove an unconditional I/O or latency win.
