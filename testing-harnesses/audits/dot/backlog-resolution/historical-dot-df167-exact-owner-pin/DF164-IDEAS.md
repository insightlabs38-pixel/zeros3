# Ideas beyond DF164
1. **Envelope headers in the stub.** Offload could keep each envelope's header and frame table in the local read index, as it keeps block tables and dictionaries. A chain would then open without a
   request and its programs could be planned at once: one round trip less on every cold read of a delta, for a few KB per object. It needs a new kind in the read index and so a fence.
2. **Depth priced at the tier.** The optimizer prices a delta chain by CPU and bytes. For contents about to be offloaded each level also costs a round trip that no plan can remove.

