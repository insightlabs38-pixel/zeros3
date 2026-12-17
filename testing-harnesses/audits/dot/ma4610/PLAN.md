# MA4610: do not accumulate a trailer for individual remote pack proof
The verifier streams every byte into SHA-256, but also accumulates a
tail even for plain packs whose branch never consumes it. Compare
the original full proof with an equivalent pack-hash-only writer,
retaining the genuine exact bundle trailer check. Read real signed
individual packs and bundled bodies; compare hashes/GET bytes,
request counts and combined local server/client allocations. No
remote proof, format, cache or durability change.
