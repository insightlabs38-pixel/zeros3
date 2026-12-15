# MA3822: clean executable publication without whole-body clone

Write the canonical body and unit table separately to the same
temporary file and hash writer. File, digest, canon body, component
IDs and original replay remain exact. The original error/cleanup
path is unchanged; no buffers are retained by this change.

Exact normal production version lifecycle, native compiler and
Windows PE, and producer source check. Race of the exact canonical
and function-table controls plus both Linux builds and patch/inverse.
[MA3794](../ma3794/README.md) separately prices the memory win; timing
was mixed. Standalone on exact DF108/109 only, not an automatic merge.
