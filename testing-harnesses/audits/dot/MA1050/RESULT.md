# MA1050: qualified verified-uniform anchor shortcut

Clean opt-in audit patch artifact on top of MA1038; combined patch applies to integrated DF65/66 097a411. Only proved-wholly-uniform scanner chunks take the fast path. Do not apply the sampled near-uniform hint or the smaller scan chunk experiment.

- Early probes alone cannot choose it: every byte of the fixed scanner chunk is checked. A constant window has one hash; the first p.Slots attempts suffice in the existing insert-only bounded probe table. Same placement, read bounds, digest and order.
- Exact table equivalence on real, unrelated, zero, uniform and nearly-uniform fixtures across widths and slot budgets. Exact coded window records and full reconstruct on three sparse/repetitive fixtures; four focused, three race checks and Linux amd64/arm64 standalone builds passed.
- MA1047 leaf measurements on 32 MiB: sampled constant case allocated 272→21 MB, with unchanged four anchors, and zeros scanned roughly 10× faster on this CPU. Ordinary random and Git TAR stayed near the controls. This is a data-dependent memory/CPU improvement, not a whole-store claim.
- Apply add-on.patch after MA1038, or combined.patch directly to the pinned integrated source; do not apply both.
