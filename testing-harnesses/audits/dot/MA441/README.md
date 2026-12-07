# MA441: borrow the verified Parquet member directory

Apply the same split directory optimization to Parquet, including resolving stream-node IDs without copying the raw digest table. Parsed member bounds and exact data reconstruction remain unchanged. Existing noncanonical splits keep the old wire-parser fallback; new serialization creates the same bytes. No format version, verification, or index encoding changes.

Seven actual Parquet layout fixtures plus a 32,768-member parsed directory control preserved original wire fields, byte outputs and component work. The controlled 600 range replays matched; per-operation allocations on the diagnostic fell 12.24 to 9.96 MB. These are cold local allocation measurements on a deliberately large member table, not physical bytes or a remote latency claim. Apply after MA440. The exact cumulative source passed native producer/output identity, focused race with parallel replay, standalone vet/build and full overlay reconstruction.
