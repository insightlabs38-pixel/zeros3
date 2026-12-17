# MA4904: reuse already-canonical descriptor digests

A 15-object signed two-peer replication fixture repeatedly transferred changed metadata with all chunks resident. Both experimental paths reuse only validated 64-byte lowercase digests decoded from the peer descriptor; mixed case still goes through the original normalization and the original decoder still checks length, characters and refusal text. This experiment does not change the stored digest or wire format.

Both prototypes generally reduced total allocations, but neither produced a stable CPU, wall-time or retained-heap win. Notably IndexAny retained more heap in the ordinary lane and the scalar check retained more under race. This does not prove retention regressed: process-wide post-GC deltas vary with the fixture and workload. Hold both, independently of MA4900. A next step would isolate ownership of decoded descriptor strings and use unfragmented as well as high-reference cases before reassessing. No production patch.
