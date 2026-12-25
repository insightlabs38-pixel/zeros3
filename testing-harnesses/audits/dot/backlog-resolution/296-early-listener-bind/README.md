# 296 — reserve the server listener before opening storage (DF124)
Accepted independent patch against owner 1fc9e1f78ea8fee80fd1e4dcdf62f056dd8012de (source de6605d6d733d87d1abbf3f839be305e9b36b86d), modified source 8598f74689f46c979d0a14348c85e0b32c8b330f. No cumulative integration.
The native command validates options and TLS pair before reserving the existing configured TCP listener, then opens storage and serves on that same listener. It retains net/http's empty-address defaults (:http or :https), readiness context, existing shutdown and TLS behavior. The listener is closed on early return.
The stock subprocess created a store before failing on an occupied locally owned port; the candidate failed without creating it. One-run startup wall stock 11.30 ms, candidate 37.51 ms: no faster-startup claim. Actual successful bind on ephemeral loopback port, HTTP and TLS using locally generated trusted test certificate, ordinary expected 403 on unsigned request, graceful SIGTERM and released socket in both arms. Normal, focused race and compiled producer identity pass. Exact patch replay digest recorded. No remote testing, format change or unrelated modification.
Reproduce with Go 1.27: go test -v zeros3.go zeros3_backlog_serve296_test.go; go test -race -v zeros3.go zeros3_backlog_serve296_test.go; go test -v zeros3.go zeros3_backlog_identity_test.go -run TestDF45ProducerIdentity (identity test reads source in cwd).


## Complete independent evidence

The numbered evidence-*.b64 files in this directory are consecutive parts of one base64 stream. Concatenate them in lexical order, decode using a standard base64 decoder, verify SHA-256 6051ee284b494a591ea3adf51c1b021106f1e52d9901e60d1bbeb32ce6ec769b, and unzip. The ZIP holds the exact original per-study files (source/tests, patches, raw receipts and fixture instructions). Use the recorded owner pin. This is not consolidated code.

The standalone native.patch is the same exact original patch as native.patch in the evidence archive.
