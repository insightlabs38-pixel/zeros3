# LR275: Does revision lineage rescue delta candidates outside the native sketch shortlist?

**Frozen before pricing.** Run a bounded transfer on four genuine curl releases and four Lua releases (independent holdout). Extract immutable regular file payloads 1–64KiB; the released tar member has a stable name stripped of the one top-level directory. Consider new content in revisions three and four only, with a previously different same-name candidate and at least one sketch match. Same extension and relative size [1/2, 2] constrain sketch peers. Deterministically sample curl by SHA256 of release/path, use every eligible Lua target, and compare under an equal eight-unique-content cap:

1. Bottom-16 feature ranking with the native multiplier and one-point same-key bonus.
2. Historical candidates with matching sketches first, then default rank.
3. One newest same-path candidate regardless of sketch agreement, then default rank.
4. All retained older same-path candidates first, then default rank.

Each candidate under test uses the native delta matcher and exact byte replay reconstructed from literal/COPY ops. Charge compressed envelope bytes including reference/frame overhead and a direct literal control. Count wins, ties, losses, and direct and per-method byte sums separately by family and revision. Note sample selection: no claim about all members, run-time throughput, or native optimizer persistence. Current-generation candidates from the whole available archive are legal here: this is a sealed offline object-history model, not an online ingestion replica. There is no future-release data.

Gate: at equal candidate count, reserve a slot only if it improves aggregate modeled bytes by at least 2% in each family, without a greater-than-4096 B single-target loss or worsening the last held-out release. Then qualify the actual solver, authenticated graph/order policy, pack locality and survivor costs; don't infer any full-store win from envelope bytes. No format proposal or global sequence cutoff.
