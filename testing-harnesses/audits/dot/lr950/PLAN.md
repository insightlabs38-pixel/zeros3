# LR950: compressed metadata lookup ideas vs the actual archive scan

- [An Evaluation of B-tree Compression Techniques](https://link.springer.com/article/10.1007/s00778-025-00950-8), §§2.5 and 3.3: restart distance trades in-node reconstruction for metadata and branching; it was not generally favorable in their in-memory experiment.
- [B-Trees Are Back](https://www.cs.cit.tum.de/fileadmin/w00cfj/dis/papers/btrees-are-back.pdf), §§4.1–4.2: head discrimination depends on key corpus; scans saw less benefit than point operations.
- [Two-level massive string dictionaries](https://doi.org/10.1016/j.is.2024.102490): indexing first strings outside the compressed block applies to membership and rank workloads, not a full archive verifier.

Inference for ZeroS3: the metadata-page archive has a single decoder
consumer, its full authenticated walker, which visits every key and
decodes every object. Restarts/truncated heads cannot eliminate that
required walk. Do not add a second index or change canonical bytes
for an unused point-lookup path. Test an implementation-only variant
that reconstructs an owned key into one exact-size allocation instead
of cloning then potentially growing. Measure actual full native walks
of authenticated in-memory page images, including high-entropy controls,
not speculative search complexity or storage latency.
