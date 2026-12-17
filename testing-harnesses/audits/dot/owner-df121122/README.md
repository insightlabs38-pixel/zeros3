# DF121/122 audit source pin

Read-only `research/next` closure: `fe1f3f017942d4dcfe8c014a63dd1c8ed72c7b94`.
Git tree: `21bfba12500075057e85a427ff0d93401369bcd7`. Engine Git blob:
`3b2c46962e26fab7be202164469df936a8bc9c11`. The GitHub tree and
immutable GitHub archive matched all **393 root input blobs**, including go.mod.
The old DF119/120 receipts remain pinned to their own owner and are not replayed.

- [DF121](https://github.com/insightlabs38-pixel/zeros3/blob/fe1f3f017942d4dcfe8c014a63dd1c8ed72c7b94/testing-harnesses/deep-frontier/DF121/README.md):
  same-store fork and snapshot restore in ordered authenticated batches.
  First scope: avoid full chunk-list expansion for a fork already settled
  by a descriptor; preserve wire results, authority checks and commit order.
- [DF122](https://github.com/insightlabs38-pixel/zeros3/blob/fe1f3f017942d4dcfe8c014a63dd1c8ed72c7b94/testing-harnesses/deep-frontier/DF122/README.md):
  exclusive offline repack verifies carry at seal and binds the result to
  the replacement; other paths keep the existing full gate.
  First scope: model and measure exact carried-proof CPU and allocation
  under cold tiers separately from read traffic, with full decode unchanged.

[MA4680](../ma4680/PLAN.md) is staged behind the existing native queue.
This is a verified source inventory, not qualification of any new patch.

## Source triage: hold a tempting group-boundary optimization

Do not cache a prepared overflow manifest just to avoid an apparent second
preparation at the namespace group's byte cut. In this pin a read-ahead slice
has at most 128 entries; `prepareDeferred(man, nil)` contributes at most one
64 KiB inline manifest per entry. A non-inline manifest is written separately
and contributes no deferred bytes. Thus one slice is at most 8 MiB, equal
to the normal `txnGroupMaxBytes`; the cut checks strict greater-than.
Smaller test-only caps and the common root-commit scheduler can still cut
groups; neither justifies changing preparation order or snapshot witnesses.

[LR1146](../lr1146/README.md) and [MA4684](../ma4684/PLAN.md) independently
price retained same-epoch replies without changing their lifetime.
