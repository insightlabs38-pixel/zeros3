# MA2534: one-round gzip on the real signed describe response

Wrap only the test peer's response after the unmodified signed engine has
validated the actual request. Compare stock and negotiated gzip on loopback
and with an imposed 5 MiB/s response delay. Verify that Go's transparent
decoding produces the exact previous JSON, that a client without compression
negotiation gets plain JSON, and that the existing decompressed-response cap
still rejects a real valid response one byte beyond the chosen limit.

No production headers or negotiation behavior are changed. The wrapper
is an experiment, and its request check deliberately exercises the
standard Go client path, not general production Accept-Encoding negotiation.

Result: all 36 signed-request observations restored exact JSON. The
decoded-limit check rejected the real response at its original size
minus one, even when the compressed bytes fit. Without negotiation
the baseline bytes were returned. At simulated 5 MiB/s the warm
curl request 38.4–38.6→3.7 ms and CMake 85.3–85.4→10.8 ms; on unthrottled
loopback gzip added roughly 0.8–1.6 ms. Candidate is deliberately opt-in.
