# MA5026: price the preprocessing before retired-pack unlinks

Stock sorts all retire entries under the retire mutex, then filters ones
not swapped. Compare a one-time ready filter, a no-concatenation comparator,
and both. The only writer to the retirement map uses tier.String: hot,
warm, cold are distinct and no string is a prefix of another. Therefore
the tuple comparator preserves concatenated order on actual map keys.
Exact order protects hook timing, stop-at-first-error and reclaimed byte
accounting. Stage uses production source shapes and exact inverse can
be built later. No physical speed claim from this in-memory sort probe.
