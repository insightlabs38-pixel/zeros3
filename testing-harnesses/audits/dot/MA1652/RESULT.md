# MA1652: qualify the exact segment digest candidate filter

Pinned DF77/78 `6f3505b4ce112793e6ea6245bd2485b0f8933416`,
engine blob `4eda202b6796f965c3d532772ecff10648ae3a61`.
[Standalone patch](df7778-exact-segment-digest-candidates.patch).

A digest repeated in the ordered record list necessarily shares
its existing repeated bit. Only those bit slots enter the exact
full-digest map. The final equality test and first repeat position
are unchanged. The capacity hint is no larger than the number of
candidate records. Early record-array sizing is not included.

[MA1649](../MA1649/RESULT.md) confirmed lower allocated bytes in
whole owner/shared opens on top of MA1646, with less effect on wide
tails and no general startup-time gain. This patch is standalone
on the pinned engine, without stacking source stamps.

Qualification checks exact first-equal index on deterministic
digest lists, native opened checkpoints across both owner modes,
and signed bytes. No format or checks are removed.

Four focused and three race tests, both Linux builds, exact
zero-fuzz reapplication and the producer identity check passed.
No compatibility or write-default changes.
