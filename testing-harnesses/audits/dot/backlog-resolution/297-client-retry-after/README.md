# 297 — bounded HTTP Retry-After in replay-safe client operations (DF124)
Independent accepted patch against DF147 owner 1fc9e1f78ea8fee80fd1e4dcdf62f056dd8012de; source de6605d6d733d87d1abbf3f839be305e9b36b86d; modified ba2736a64060708738d02685bc05216b8a60e7ff. No cumulative integration.
RFC 9110 §10.2.3: https://www.rfc-editor.org/rfc/rfc9110.html#section-10.2.3
Existing replay-safe buffered and streaming calls honor valid 429/503 delta-seconds and HTTP-date hints up to a 30-second automatic wait budget, retaining existing jitter floor and attempt budget. Longer valid hints return the response intact; absent/malformed hints retain original jitter. No server-side advertisement, no retry extension to mutations. Existing independent retry sites retain old peerBackoff signature compatibility.
Controlled native single-worker gate on a locally owned HTTP fixture, occupied for 750 ms, returned Retry-After: 1 with 503. Stock exhausted three attempts at 257/199 ms; candidate succeeded on its second call after 1.011/1.044 s, with matching complete response. Race 1.36/1.05 s and helper tests pass. This is not production overload or throughput evidence; server hint policy remains separate. Long hint passes through response/body, ordinary POST does not retry, valid date, numeric delay and cancellation checked. Compiled producer identity and exact independent replay pass.
Initial race harness command omitted the candidate expectation environment and candidate-specific test file, asserting stock behavior against the successful candidate. The failed attempt is retained. Corrected command uses both test files and ZEROS3_BACKLOG_297_EXPECT_HINT=1; passes.
Use Go 1.27: ZEROS3_BACKLOG_297_EXPECT_HINT=1 go test -v zeros3.go zeros3_backlog_retry297*test.go; same with -race. For owner stock omit candidate-specific file and expectation environment. Run TestDF45ProducerIdentity in source directory.


## Complete independent evidence

The numbered evidence-*.b64 files in this directory are consecutive parts of one base64 stream. Concatenate them in lexical order, decode using a standard base64 decoder, verify SHA-256 d29977d701ed6777e0e587879c947e3195f418e3338182980e2f93825ec9230a, and unzip. The ZIP holds the exact original per-study files (source/tests, patches, raw receipts and fixture instructions). Use the recorded owner pin. This is not consolidated code.

The standalone native.patch is the same exact original patch as native.patch in the evidence archive.
