# MA4656: exact backup path scanning and canonical output formatting

Two independent microbenchmarks on the old signed inventory format.
Use a single byte/component validation pass instead of splitting a
string; separately, append lowercase digest/decimal size/path into a
reused output line rather than calling a general formatter. Compare
every emitted byte, write-call shape and injected writer error,
and run the original strict inventory decoder on the resulting files.
Use public Go source names, pathological legal length, and invalid
components. No capture patch until both selective changes are priced.
