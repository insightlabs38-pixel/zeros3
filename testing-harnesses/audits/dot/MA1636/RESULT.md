# MA1636: isolate the extra-checksum prefix wait in DF78

DF77/78 `6f3505b4ce112793e6ea6245bd2485b0f8933416`.
When completion computes an additional checksum over the body,
its assembler reads every byte and does not consume the background
SHA-256 prefix. The original request nevertheless waits for a
running prefix worker. Trial keeps the hold but skips that wait
when the extra hasher is non-nil. The worker is still subject to
the same cancellation, close and publication checks.

Signed two-part, 12 MiB completions with a resident background
worker held at a test gate:

| Full-object checksum | Incumbent | Trial |
|---|---|---|
| CRC32C | Waited | Completed while the worker was still held |
| SHA-256 | Waited | Still waited |

All four restored the same canonical 176-reference list and
object identity. The test checks ordering, not a claim about
milliseconds saved in production. No checksum or digest check
is removed. This experiment is not yet a qualified patch.
