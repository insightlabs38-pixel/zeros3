# DF80/DF81 audit handoff
Pinned engine: `4074ce8cc838b1dfee37962979978d1adcefa1ea`.
These are audit artifacts. No release branch or serving default changed.

## Qualified patches
1. [MA2012 remote/backup portfolio](MA2012/README.md): six exact
   reductions covering sparse restore buffers, remote verifier suffixes,
   local verifier scratch, and index recency/header/projection.
   16 focused, 15 race, Linux amd64 and arm64.
2. [MA2024 disk serialization scratch](MA2024/README.md): identical
   persistent bytes and validation, transient allocation down across all
   paired tests. Five focused, four race, both Linux builds.
3. [MA2019 recall selection](MA2019/README.md): true large-list setup
   and dry-run allocation, not whole transfer latency. Five focused,
   four race, both Linux builds.

Each patch is independently producer-stamped. Where implementation
hunks are disjoint, stacking still requires regenerating the source
producer stamp and rerunning focused qualification.

## Preserve as experiments
- [MA2023](MA2023/README.md): scoped deep Verify admits into slack
  without evicting hot pages. Useful under pressure; no default. No claim
  for auxiliary authority paths or exact physical cap.
- [LR647](LR647/README.md) and [LR650](LR650/README.md): bounded hot
  copy cut repeated historical promotion wire materially. Read-ahead
  fueled copy overfetch; scope suppression so serving stays intact.
- [LR649](LR649/README.md): full grouped restore strongly reduces
  GET count on dense bundles. Wall at constrained bandwidth/mixed
  layouts does not justify a global default.
- [MA2022](MA2022/README.md): one shared fast page hedge can help
  many readers, but correlated delay does not; retain no-default result.
- [LR651](LR651/README.md), [LR653](LR653/README.md): reject target
  sampling as default and don't add a blanket reuse cache. Exact reader
  bytes do not imply unchanged storage costs or practical reuse.
