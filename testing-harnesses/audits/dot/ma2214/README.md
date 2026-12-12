# MA2214: Counterfactual member order in actual release bundles

Capture pack-relative whole-record prefetch intervals for four pinned release tar streams per family (current signed reads, history via the embedded reader). All restores match the input bytes or SHA-256. The shell launcher uses the existing local, pinned LR631 corpus. The model preserves exact bundle membership, pack sizes and within-stub coalescing; it enumerates both orders for each observed two-stub bundle.

Stock order is at least as good by aggregate page runs then page bytes for nginx and zstd, with either zero or one additional page allowed when joining runs. The alternate order never reduced the number of modeled runs for any read. Nginx's alternate adds one or two 16 KiB pages on every read; in zstd a page moves between two older histories with no net improvement.

This is geometry, not GET or latency replay. The union is a modeled lower bound on separate contiguous requests, ignoring actual fanout and protocol split. Full chunks only: changing object offsets can change authenticated raw sub-block alignment, which this model does not approximate. No need to republish existing bundles or widen scope on this result.
