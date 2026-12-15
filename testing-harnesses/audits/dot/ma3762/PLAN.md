# MA3762: restore server-ingress request target in direct timing harness

The first MA3746 loopback stock lane returned exact bytes and confirmed
zero STORED overlap on all short signed ranges. The in-process control
failed because it passed an outgoing *http.Request directly to the
handler without the RequestURI supplied by an actual HTTP server.
Preserve the original evidence and normalize only the direct harness's
raw request target before timing. Keep both tested engines, archive,
selection criteria and exact signed bytes bound to the original plan.
