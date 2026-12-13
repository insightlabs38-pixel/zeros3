# LR746: check the dead-extent conclusion against digest layout and snapshots

Repeat LR745 using the native digest order rather than default locality.
Replace history-retention gating with an actual snapshot of the first
release. Prune all ordinary versions before measuring either phase: first
with the snapshot still present, then after removing that single snapshot
from the disposable fixture. The old chunks must be kept while the snapshot
exists despite removed ordinary history. Check two authentic corpora in
raw and compressed modes, actual allocated-byte changes only on separate
scratch copies, all non-target bytes, and original-store deep verification.
Treat layout sensitivity as a storage frontier choice, not permission to
discard data in original packs.

Result: all eight lanes passed, with zero dead records while the snapshot
held the first release, even after ordinary history was pruned. Once the
snapshot was removed, digest order spread curl's expired records over
seven partially dead packs and left no full disposable pack. Scratch
reclaim was 764 KiB raw or 72 KiB compressed. Under default locality
(LR745), ordinary whole-pack deletion alone could already free 1.18 MB raw
or 389 KB compressed, without punching holes. CMake remained 8 KiB raw
and zero compressed. The useful engineering conclusion is to keep the
locality default, not to add a discard-aware pack format on this evidence.
