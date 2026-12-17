# MA4798: real CLI readiness notice

DF123/124 pristine owner. Real stock and candidate CLI subprocesses.
Stock emitted a listening line before refusing both an occupied
port and invalid TLS files. Candidate refused both equally
but did not emit a premature positive. Successful candidate
HTTP and TLS each returned their actual ephemeral endpoint;
the test used it immediately for signed ListBuckets and exact
matched the stock HTTP body. The TLS peer trusted the local
test certificate normally. All three reachable cases shut
down cleanly on SIGTERM. No serving/deadline/auth changes.

The hook returns the same background context and uses the
same standard library [listener lifecycle](https://go.dev/src/net/http/server.go).
The line means bound and configured, not a health proof.
Preserved exact forward/inverse patches and binary fingerprints.
This is the targeted CLI witness, not a full-owner race/build gate.
