# Exact serialized update crossover

All 20 actual producer/control cases reconstructed the exact target physical shard and selected the smaller existing FileTreeOp JSONL representation (panel.exit 0). Four unchanged, nine delta, seven full. Actual raw tensor and constant controls, and actual Zstd tensor data, preferred delta for one through three changed inner slots and full at four. Low-entropy Zstd preferred full for all changed counts: full operation 350 bytes versus delta options 851/704/557/410 bytes. No arbitrary percent-changed threshold is sufficient for both codecs and distributions.

This is a portable operation serialization reference, not an implemented native planner, network benchmark, or default change. A separate native test using authenticated physical extent identity and existing atomic apply has been queued (2036).
