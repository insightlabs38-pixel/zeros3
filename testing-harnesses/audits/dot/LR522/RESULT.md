# LR522: coalesce existing page coverage, not new bundle gaps

[Ranged read coalescing in Doris](https://github.com/apache/doris/issues/67611)
and [consumer-ordered ObjectCache reads](https://arxiv.org/pdf/2605.22850)
motivate composing byte ranges without treating one entire backing
object as the read unit. ZeroS3 has a distinct constraint: every
requested payload must still be verified against its existing
pack/index boundaries.

For the same remote object, first take each member's original
prefetch ranges and page rounding. A second, zero-gap merge of the
page union cannot add new **requested** pages. Reapplying a positive
gap across member boundaries can. This statement is about geometric
coverage before dynamic cache admission, not what was fetched.

In a 24-member model at a 1 MiB request cap, full old coverage
coalesces from 24 runs to 13 with exactly the same page bytes.
Partial/sparse shapes retain 24 exact runs; allowing extra 256 KiB
gaps cuts the requests but adds 24–57% bytes. Native MA1553 saw
the same directional reversal. Dynamic budget, pending page
ownership and the whole-read control remain separate native checks.
