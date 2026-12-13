# MA2703: portable qualification pilot

The root qualifier applied all sealed patch steps to the exact materialized
owner sources and ran 11 focused tests on Linux amd64. It built both
compatibility peer executables from pinned source files and checked both
release archive SHA-256 sums. Each pinned source mode reproduced its
recorded engine blob.

This pilot covers the sealed mode with `QUALIFY_FOCUS_ONLY=1`. It is not
a rerun of the race/cross-architecture checks; the original native
receipts record those. Temporary absolute paths are removed from the
portable transcript, with test names, results and digests left intact.
