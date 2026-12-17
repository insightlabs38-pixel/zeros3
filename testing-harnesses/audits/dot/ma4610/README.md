# MA4610: hash a plain pack without storing an unused trailer

Both arms prove the entire signed object stream. Only the plain-pack
writer changed: it hashes the stream without retaining bytes that the
individual-pack path never uses. The genuine bundle control still uses
the original trailer writer and membership parser.

For six individual packs, each measured arm read 6,678,780 bytes in
six successful GETs. Ordinary median combined client/server allocation
fell 38.0→1.91 MB; race allocation 36.79→1.83 MB. All four ordinary
paired plain-pack rounds were faster on loopback (median 17.0→8.7 ms).
This is not WAN timing. The bundle control offered no consistent gain
and did not change verification. Both test lanes passed.

[MA4650](../ma4650/PLAN.md) stages the standalone candidate and a real
short-response retry control. The MA4612 genuine bundle ring remains
a separate experiment.
