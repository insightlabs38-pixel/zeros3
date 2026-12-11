# MA1634: carry encode-once manifest spill across DF75 publication

Pinned DF77/78 `6f3505b4ce112793e6ea6245bd2485b0f8933416`,
engine blob `4eda202b6796f965c3d532772ecff10648ae3a61`.
[Standalone patch](manifest-spill-encode-once-df7778.patch).

Reuses serialized bytes when the segment-size check selects a separate
manifest file. The same SHA-256, sync locations, cutoff, publication
unit and replay rules are kept. The DF75 preparation callback still
runs after the transaction's root commit. The split writer stays split.

Keep this instead of applying [MA1626](../MA1626/RESULT.md) from
DF73/74 to the newer engine. The older allocation delta is not
an end-to-end prediction for DF77/78.

Valid signed PUT, COPY and reopened range checks covered both
publication modes and JSON/compact compatibility. A small object
with large metadata exercises the deferred sink spill directly.
The DF56 single-barrier and DF75 writer-selection controls passed.

Passed five focused and four race tests, both Linux builds, and
exact zero-fuzz reconstruction with the same producer table and
a regenerated source seal. Each run checked 52 signed reopened
ranges, including the edge case with large metadata on a small body.
