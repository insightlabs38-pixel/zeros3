# LR1144: bound verification scratch before changing what gets checked

- [Data Domain, FAST 2017](https://www.usenix.org/system/files/conference/fast17/fast17-douglis.pdf)
  separates logical enumeration and sequential physical copying; its copy work
  bound is useful, not a proof that ZeroS3 can skip its own hash checks.
- [Apple ACOS, FAST 2026](https://www.usenix.org/system/files/fast26-baron-updated.pdf)
  describes copying under sealed-container ownership, and separate whole-object
  and segment durability checks. These are not interchangeable proofs. Its
  cluster compaction schedule does not measure this implementation's behavior.
- [Metadata Write-Once, OSDI 2025](https://www.usenix.org/system/files/osdi25-pan.pdf)
  motivates separating reusable immutable payload work from ordered metadata
  publication. The paper's persistent-memory assumptions do not transfer to
  ZeroS3's ordinary ext4 outcome or establish a safe change to the barrier.

DF122 already carries a fresh exact seal through exclusive offline publication.
Keep that proof and its fallback. One independently actionable cost is that the
full verifier reserves a maximum stored-record buffer per pack and reserves a
second maximum on the first non-raw record. The verified index already bounds
both. [MA4682](../ma4682/PLAN.md) tests actual decoded and stored coverage and
allocation separately on native replacement packs. Check ordinary, race and
wide/full-chunk controls before adopting. No format, checksum or policy change.
