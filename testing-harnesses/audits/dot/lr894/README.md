# LR894: Piece stripes reduce exact proof reads when offsets align

[Declarative IO, OSDI 2026](https://www.usenix.org/system/files/osdi26-athlur.pdf)
motivates scheduling related maintenance accesses close together.
Here a bounded serial pass advances independent full SHA-256
proofs by one piece at a time. It uses the production verified
pin resolver, a shared transient buffer and the normal checked
piece pool. This is not a delta-body shortcut or a change in
what is proven.

| 128 KiB checked-piece pool | Stock serial → eight-job stripe storage entries |
| --- | ---: |
| Aligned shared pins | 136 → 24 |
| Reversed piece-order holdout | 115 → 36 |
| Rotated pieces | 136 → 136 |
| Disjoint pins | 136 → 136 |

The aligned case went 136→72→40→24 as group width rose from
one to two, four and eight. At width eight it allocated 0.82 MB
instead of 5.77 MB stock, and width one with the same small
context buffer still allocated 5.50 MB. At a 1 MiB pool normal
serial verification already matches the read count. Both normal
and race matched all 60 receipts, including exact missing vs
mismatched body diagnoses and all valid hashes.

Claimed bytes are lengths at real storage entry, not device
reads, network bytes, RSS, or full-command time. Fixtures use
real stored pins with intentionally structured bytes. [LR895](../lr895/README.md)
rules out assuming the same gain for curl release archives or
large changing source members. No default or changed format.
