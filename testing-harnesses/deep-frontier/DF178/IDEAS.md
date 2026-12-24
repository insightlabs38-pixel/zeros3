# Ideas beyond DF178
1. **Digests of parts.** If a woven row or a cut extent also named the digest of its own bytes, a single rank could be proved alone, and no chunk would be fetched whole at the ends of tensors.
2. **Peers as sources.** Hosts that restore the same generation at once could take chunks from each other; every chunk is proved, so no peer needs trust.
3. **Boxes straight into device memory.** The Safetensors answer has its offsets first; a client could pin and stage per tensor instead of holding the answer.
