# MA3427: verify bulk response against the same binary request digest
The signed fetch path normalizes each hex digest when encoding the
request, then converts the returned fixed digest to hex and lowercases
the input again. Use the immutable binary request digest as the
expected value, leaving the existing independent payload SHA-256,
length/order checks, duplicate guards and verified-prefix delivery
unchanged. Measure actual signed near-record-cap fetches with both
mixed-case and lowercase descriptors; run the existing defensive
framing and replication tests for the trial mode.

Run a factorial second arm: the sequential frame parser may retain
one small descriptor scratch instead of allocating it per record.
Returned digests and lengths are values, not views into this scratch;
payload ownership is unchanged. Run the existing decoder count,
length and trailing-data guards with this arm too. This compares the
two independent effects and their interaction in one native build.
