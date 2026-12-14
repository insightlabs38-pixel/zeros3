# MA2962 · Qualify shared validation without opting into two passes

Start with the byte-exact MA2951 scratch build. Materialize arrays
as before when callers ask for decoded records; suppress them only
in regroup's initial validation. Keep the published path, scratch
ownership, on-disk bytes and durable boundaries unchanged. Strip
the experimental writer and controls. Check real pin/delta/rep
usage, malformed-data rejection from the normal suites, signed
legacy regroup and both abrupt-process restarts, normally and
under race. Stamp once, verify unchanged producer closures,
then build Linux amd64 and arm64. MA2959's wide allocation gain
is a hypothesis for adoption, not a serving speed claim.
