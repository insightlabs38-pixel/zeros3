# LR1156: metadata overlap is not permission to publish unverified bytes

[PACE, Dec 14, 2026 preprint, §3 and §5.6](https://arxiv.org/html/2612.23372v1)
lets readers resolve a pending reference to an application-specific
default that cannot later be overwritten by a delayed writer.
It still acknowledges a write only after the actual value wins.
Neither its no-op stream records nor its empty VCS commit is an
acceptable substitute for an acknowledged ZeroS3 namespace version.

Inference for the current audit: a speculative hint for a representation
rewrite may overlap work if a protected old copy serves the same exact
bytes; a namespace update is different. Nothing should retire the
old representation before the newly published one has exact proof.
Do not replace the existing verification/durability order with the
paper's conditional-write protocol.

The [finite model](model.js) enumerates reachable states with durable
target verification, reference publication, grace, collection and
restart. Strict proof-before-visibility passes both modeled contents.
A hint before proof also passes when an identical verified old copy
stays protected and ACK/collection still need proof; on a new value
the hint rule waits for proof. Eager publication without that guard
can expose a new version with only old bytes; eager collection can
lose the last usable copy even when the intended content is unchanged.
This illustrates the invariant, not a stock defect or timing result.

[MA4742](../ma4742/README.md) directly measures verified old/new overlap
and grace in the existing flow. Moving work earlier is only worth
testing if it retains those checks, and if golden crash/reopen receipts
show the same version, bytes and identity at each boundary.
