# MA4880: bounded v1 current-object descriptor writer

One producer stamp from pinned DF123/124
`f6020da0439d4ae0cfb017bd66b943afba88cefd`.
This carries the compact verified-manifest writer, not the alternative
MA4866 patch stacked underneath it. Standalone forward and inverse
patches are included. Publication is on the audit branch only.

The direct v1 current, non-closure route can stream from the same
already-verified manifest view used by the old handler. Large replies
with at least 1,024 references declare exact bytes and use up to 32 KiB
of chunk-output scratch. Retained, closure, snapshot, native batch
capture, small replies, unusual headers and size refusals are not
converted to this stream. Partial writes never restart buffered output.

The performance evidence comes from [MA4876](../ma4876/RESULT.md) and
[MA4878](../ma4878/RESULT.md), not global latency extrapolation.
Independent four-client holdout on 768 MiB logical objects:
34.269 to 4.847 MB allocations, median wall 26.869 to 6.430 ms.
Controls already declared Content-Length. No disk format, auth,
negotiation, S3 semantics or production branch change.

This producer passed nine ordinary and nine race groups with explicit
signed H1/H2 (including bounded errors, closes, retained and closure),
and two additional signed/writer groups under retire-all. The three
original retire-all selection groups were run unchanged on both the
exact pristine owner and candidate: two passed on both; the same
pre-replication fixture failure reproduced on both. This is parity,
not a claim that the retire-all selection is green. Legacy peer used
the real verified historical generation described in HISTORICAL.md.

Both Linux builds, independently checked forward/inverse application,
verified test and cross-build digests, and all recorded phase receipts
are included. Historical test fixture bytes were verified before build.
