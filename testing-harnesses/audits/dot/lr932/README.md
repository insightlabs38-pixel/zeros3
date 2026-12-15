# LR932: compatibility-framed history output without all-row JSON
The current Go [encoding/json encoder source](https://go.dev/src/encoding/json/stream.go)
serializes a complete top-level value before writing;
the [Go JSON API discussion](https://go.dev/blog/jsonv2)
separates streaming token access from the compatibility
encoder. Recent [VLDB Journal work on JSON streams](https://www.jaelgareau.com/en/publication/gareau_lemire-vldb26/paper.pdf)
targets an input parser and record framing, not ZeroS3 CLI
output. Their performance results do not transfer. The
relevant distinction is processing records separately while
preserving the caller-visible framing.

Hosted structural model preserves one complete pretty JSON
array (not NDJSON). At 65,536 synthetic version-shaped
rows, compact form is 13.91 MB and pretty output 16.69 MB;
largest retained per-row text is 272 nominal bytes plus a
64 KiB writer, excluding the existing input history.
Model uses JS UTF-8/text semantics: not Go heap or Go byte
proof. Native MA3604 checks Go output hashes and sampled
heap with the receiver discarding payload bytes.
