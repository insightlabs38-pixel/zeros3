# MA3021 · Preferred integrated DF92/93 audit portfolio

Apply [sealed-df9293-portfolio-with-client-diff-sparse-delta.patch](sealed-df9293-portfolio-with-client-diff-sparse-delta.patch)
directly to DF92/93 close `619728c8156c3cf814211c0eee9e356c83e35194`,
owner engine `bcdd973656f44d850732d9949b40186f7c7b0b07`.
This replaces MA3013 plus standalone MA3015, MA3017 and MA3020.
Do not stack source stamps. Includes the measured reachability,
catalog and export changes, sparse-only changes-delta allocation,
fused exact diff and unused peer cancellation. Excludes physical
read reordering, uniform scratch shrink, compact inventory and
unqualified reservation/single-digest experiments.

Each constituent runtime region matched its expected pinned input
before composition. Known producer closure and existing file and
wire formats remain unchanged. Measurements remain scoped to
the individually benchmarked workloads.

All 28 normal and 28 race groups passed: signed archive and
abrupt publication, 12 exact peer cancellations, signed
restore/export, catalog corruption, sparse threshold and
independent diff math. Exact reapply and both Linux builds
passed. No fresh full root-suite run.
