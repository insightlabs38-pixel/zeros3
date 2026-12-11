# LR468: internal batching without changing LIST semantics

[AITurbo FAST26, §§3.2 and 4.2](https://www.usenix.org/system/files/fast26-hao.pdf)
makes a collection of related reads visible to a storage-side
planner. An S3 LIST page already supplies such a group
internally: it knows which immutable, verified manifests are
needed for the next response. Reorder only internal reads,
never the key order, continuation tokens, authorization, digest
proofs, or error order visible to a client. The paper's
network collective and write-durability tradeoff do not apply.

[ACOS FAST26, §§3–4](https://www.usenix.org/system/files/fast26-baron-updated.pdf)
separates object metadata from container placement. Use it as a
contrast, not justification for an extra timestamp copy in
ZeroS3's checkpoint: a duplicated time would need a new
authority and compatibility story.

Compare original per-object verified reads, packaging by pack and
offset with the same per-record descriptor release, and that order
with one retained descriptor. Test clustered, many-pack, and
descriptor-constrained fixtures independently. Count actual opens,
time, memory, and exact creation times. Candidate must not
change output shape or add a default tax to ordinary clustered
pages. A live signed and concurrent maintenance qualification is
required for any engine port.
