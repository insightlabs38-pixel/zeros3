# MA1167: bounded allocation reuse in the existing pack screen

Do not change sample order, policy, bytes counters, integrity checks, or
error handling. The current path decodes a complete pack index with fresh
memory and derives a packInfo that the recompression probe discards. Reuse
bounded row, exact duplicate-check and scan buffers per screen invocation;
large indexes stick to the original code. Separately measure index-only
and native screen timings so codec or cache costs cannot be credited to
the index change. Check tiny, normal, and above-cap controls plus exact
decisions and probe bytes. Keep it separate from all LR probe policy ideas.
