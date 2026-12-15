# MA3328: Discover publication candidates during the existing checked scan

An active segment is read and its record payloads are hashed
during validation. Transaction replay then rereads four bytes
per sufficiently large record solely to select unit candidates.
Record candidate indexes while those exact validated bytes
are still in scratch; every actual unit is still read and
authenticated by the unchanged decoder. Clamp to the final
valid prefix if a later duplicate truncated the scan. A scan
without candidate attestation takes the unchanged read path.

Price full active-segment scan + discovery (not just calls)
with two stock controls and exact authenticated unit fields.
Check actual lose-visibility-suffix redo and a live shared-open
writer cut through the new candidate path. Measure extra list
cost before contemplating a default; no on-disk metadata.

Still open the segment even when no candidate is listed, preserving
the incumbent path's file-availability error at that step.
