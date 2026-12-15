# MA3340: Reuse DF103's immutable fixed-DEFLATE encode tables

DF102 gives equal-byte fixed blocks priority, but the writer
still rebuilds both predetermined canonical tables on every
fixed record. Price precomputed table copies and direct
immutable borrowing as independent arms. Keep header choice,
dynamic codes, planner prices and exact size rejection.

Retain the full 288-symbol canonical computation (the encoder
uses 286 entries) and existing 30 five-bit distance codes.
Compare natural, forced fixed and forced dynamic paths, reused
encoders, dictionaries and one-byte-short limits. Native Go
fixtures are not a full maintenance or compression throughput
claim. Select nothing before exactness and real matched controls.

[Go's flate writer](https://go.dev/src/compress/flate/huffman_code.go)
also initializes fixed tables once. The native test independently
checks all 286 used literal/length and 30 distance entries against
the canonical DEFLATE ranges before comparing full encoded bytes.
