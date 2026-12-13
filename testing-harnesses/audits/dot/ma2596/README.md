# MA2596: generation-checked recovery on ambiguous directory commits

Candidate on the exact read-only DF88 preview. When both peers
support it, include the destination version observed by native
describe along with its existing ETag. Check it at the actual
journal publication point for both the original batch and the
single-file recovery. An unchanged ETag does not imply an
unchanged destination version. The default clean same-content
rerun must add one new version, not zero or two. Old peers
that did not advertise the atomic precondition may not replay
an ambiguous existing-object write; fresh descriptor evidence
can still prove the namespace moved to the requested data.
Control tests cover lost and never-arrived requests, fallback,
metadata-only intervening writes and old-peer advertisement.

Passed eight focused groups (0.642 s package) and four under
the race detector, on the same owner preview used in MA2594.
Clean, forwarded/reply lost, and never-arrived arms all kept
exact bytes and precisely two total versions for both files.
A concurrent same-body metadata change retained the writer's
metadata and produced one conflict while the sibling completed.
Legacy projection kept exact bytes and did not replay unguarded
existing writes; the never-arrived old-peer outcome remains
explicitly unresolved. Do not infer behavior across load
balancers with mixed advertised capability, or claim a full-suite
qualification or an integration into the owner's branch.
