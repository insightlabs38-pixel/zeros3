# LR642: lifecycle after copying a bounded restored body hot

In each LR641 fixture, kept the original cold pack and published
a verified hot copy of the promoted chunk set. Ordinary placement
then ran under the normal tier policy, followed by a protected
backup and independent local restore. Reopen and signed current
reads stayed byte-exact with zero remote GETs. Deep live checks
passed; all active parts in the restored backup matched.

| Family | Wire bytes for ordinary rebuild in LR639 | Hot copy plus ordinary placement |
| --- | ---: | ---: |
| curl | 37.83 MB | 2.08 MB |
| nginx | 11.01 MB | 2.10 MB |
| zstd | 21.09 MB | 2.16 MB |

The prototype therefore kept the local-read benefit while
reducing measured maintenance data transfer 81–94%. Its first
copy temporarily added 692,224 local allocated bytes in all
lanes. After ordinary placement, the local footprint was only
8 KiB larger than the corresponding normal rebuild. The original
cold pack still holds the duplicated data, and the backup now
restores two cold packs rather than one. Include retention and
future compaction costs when evaluating this design. No persistent
cache/no-copy alternative is implied by these fixtures yet.

[MOST, FAST 2026](https://www.usenix.org/system/files/conf%C3%A9rence/fast26/fast26spring-prepub_tu.pdf)
shows the trade between selective duplication and moving bands
of a storage hierarchy. [HotRAP, ATC 2025](https://www.usenix.org/system/files/atc25-qiu.pdf)
promotes individual hot records in an LSM. Our scoped experiment
uses immutable verified chunks and existing pack publication in
a versioned object store; neither paper's workloads or gains
are being reproduced here.

Reproduce like LR641 using LR642_EXT4 and the
TestLR642HotCopyLifecycleAndOrdinaryPlacement Go target.
