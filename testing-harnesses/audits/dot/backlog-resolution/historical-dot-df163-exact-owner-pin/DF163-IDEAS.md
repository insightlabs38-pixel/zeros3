# Ideas beyond DF163
- **Combining flat digests.** Composing reads and hashes everything because an object's identity is a flat SHA-256 and MD5. A tree hash kept beside them (of chunk digests, already stored)
  would let a composed object appear at once, with the flat digests filled in later. That changes what an ETag promises at commit time.
- **Pulling instead of pushing.** A destination that asks the source itself would save the client's hop in `transfer`; it needs credentials of one server at another.
