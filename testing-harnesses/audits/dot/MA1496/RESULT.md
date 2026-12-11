# MA1496: native read-index cache at the 32 MiB accounting cliff

Build and hash a genuine raw-pack sidecar with 53 entries. Use distinct hard-linked local fixture paths so each cache key goes through the unchanged file read, SHA-256 validation, parser and LRU. Three charging modes keep the same in-memory representation in the test: incumbent wire bytes, wire + 40 bytes/row, and wire + the projected four bytes/row. Thus the latter two measure the cost of a charging policy, not actual allocator residency. Verified row data matched on **194,778** lookups across 18 brackets.

| Tape | Incumbent wire charge | Charge all 40-byte rows | Charge projected 4-byte rows |
|---|---:|---:|---:|
| Fitting (3,133 paths) | 26.57 MB | 26.57 MB | 26.57 MB |
| Capacity cycle (3,844 paths) | 32.60 MB | 97.79 MB | 32.60 MB |
| Window shifts by 256 paths | 36.94 MB | 97.79 MB | 36.94 MB |

At the stressed boundary, incumbent charges fit 3,956 paths, full-row charging fits 3,165, and compact-row charging fits 3,860. This adversarial placement demonstrates a real capacity cliff, not expected production amplification. File-layer bytes are index file reads, not physical or remote traffic. Object headers, map overhead, Go allocator rounding and any larger budget semantics are outside the charging model.

Port the compact representation independently first; prove exact warm/cold behavior before considering a budget change. Apply the test-only diff and add the Go test at DF71/72.
