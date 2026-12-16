# MA4208: factor actual ZN7 CAS pieces from actual read offsets

On the disjoint MA4196 public inputs, hold writer geometry constant at
16K elements and its actual 32 KiB CAS writer. Compare CDC, incumbent
uniform plan, actual streamed SHA/length sequence with linear read units,
and the same actual pieces with read units derived from the emitted directory.
Capture target window, encoded payload, gap and mandatory metadata spans
without retaining candidate bytes. Check each applied SHA and length against
publication. Let unmodified measured routes and exact signed/archive
verification decide; report if the solver elects a different representation,
or if it does not. Base replay, codec work and raw packed price assumptions
remain independent approximations. Legacy on-disk plan-cache path stays
unchanged; no checksum, read behavior or emitted-format changes.

Experiment only: not a promotion patch. Cap the shadow at 128 MiB encoded
bytes / 8,192 units per offer; larger or cached candidates keep stock pricing.
Those are per-offer limits, not an overall planner memory claim. Exact
piece identities can discover genuine sharing as well as eliminate false
sharing; do not attribute all effect to better layout. The separate
identity-only audit checks the cache-off synthetic-key corner.
