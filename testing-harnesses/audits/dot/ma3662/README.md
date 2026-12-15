# MA3662: native gate for the integrated reconstruction owner

Read-only release `4064266c79cff4e8998e370d24894d95fe975aaa`,
tested upstream `d259cf504508db6e753f8501fd03e5bbcea9b55d`,
engine `eef6ce19277b07e3c3f2ecfdd416d5a4ce0cad5d`.
The 375 verified root inputs reuse 372 preceding blobs; the
new engine and both new Go test sources account for three.

Twelve ordinary groups passed across two exact receipts.
The first run's sole failure was an unavailable gzip fixture,
not a reconstruction result. GitHub supplied the fixture at
the same source commit; both its Git blob and SHA-256 match.
Only the missing restart-header group was rerun in ordinary
mode. Eleven groups also passed under race (340 seconds),
including stored and learned restart offsets, concurrent cold
first touch, the older-reader feature fence, and exact raw
frame ranges. Linux amd64 and arm64 built successfully.

This is the audit's focused gate. The upstream integrate
report separately records its fast and authority lanes; this
run did not duplicate them or claim to rerun the full suite.
