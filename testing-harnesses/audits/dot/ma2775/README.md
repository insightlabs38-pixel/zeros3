# MA2775: sealed extent storage reuse for group verification

Reapply `sealed-group-verify-extents.patch` with zero fuzz to
`fdb3c553890488ad1c9da2f38c94a96513e60944`. Output engine
`80408d6f960ed92f829c256da0a91058911aa8b5` carries the official
source stamp only; producer closures are unchanged. Independent
of MA2770, MA2771 and the optional decoder experiment.

`agVerify` reads a region into one reusable buffer, bounded to
2 MiB. Larger files keep stock behavior. Retain every existing
CRC, content parse, exact seal comparison, issue order and
partial-read check. The disk format and writes are unchanged.

On the actual 56,832-frame MA2772 history, the separately timed
diagnostic reduced whole verification allocation about 15%
shallow and 17% deep. The clean patch matches the exact shallow
and deep report and group-file digest; this is not a universal
verify latency claim. Eleven focused race cases, signed shared
reader, and Linux amd64/arm64 builds passed.
