# MA1992: combined managed backup and local restore patches

Combines MA1982, MA1987, MA1988 and MA1991 with one producer
source stamp. Apply this patch alone against the pinned DF79
source. Original producer signature sums remained unchanged and
zero-fuzz application returned the exact engine Git blob
`9b0617b8c96f5648487dee26176394ebe866c290`.

Fourteen focused tests and thirteen race tests passed. Both Linux
architectures built; arm64 was not executed. Native checks include
an exhausted scan-budget fallback, full cleanup on a failed signed
loopback read, an exact ext4 copy, concurrent verifier instances
and a public local restore that fetched 32 bundled packs in 9 GETs.
The ordinary standalone recall path passed independently.
No format changes or edits to development branches.
