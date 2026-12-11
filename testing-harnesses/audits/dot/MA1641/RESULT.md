# MA1641: jointly qualify three DF77/78 multipart and publication patches

Pinned DF77/78 `6f3505b4ce112793e6ea6245bd2485b0f8933416`,
engine blob `4eda202b6796f965c3d532772ecff10648ae3a61`.
[Combined patch](df7778-multipart-publication-workspace.patch).

Contains [MA1634](../MA1634/RESULT.md) encode-once manifest spill,
[MA1637](../MA1637/RESULT.md) private verified read buffers, and
[MA1639](../MA1639/RESULT.md) skip waiting for a SHA prefix that an
additional full-body checksum cannot use. These alternatives remain
available separately; do not stack them with this combined patch.

Apply the three exact component diffs without their old source seals,
then regenerate one source seal. Zero-fuzz reapplication reconstructs
the combined engine. The producer checksum table stays unchanged.
Neither record formats nor publication rules are modified.

Five focused and four race tests each covered the applicable spill,
replay and completion scenarios, including 18 exact signed ranges and
canonical byte/digest controls. The paged-parts reopen check passed.
No new performance aggregate or production-integration claim.

The Linux amd64 and arm64 builds also passed.
