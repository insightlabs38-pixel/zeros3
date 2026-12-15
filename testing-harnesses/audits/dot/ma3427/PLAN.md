# MA3427: verify bulk response against the same binary request digest
The signed fetch path normalizes each hex digest when encoding the
request, then converts the returned fixed digest to hex and lowercases
the input again. Use the immutable binary request digest as the
expected value, leaving the existing independent payload SHA-256,
length/order checks, duplicate guards and verified-prefix delivery
unchanged. Measure actual signed near-record-cap fetches with both
mixed-case and lowercase descriptors; run the existing defensive
framing and replication tests for the trial mode.
