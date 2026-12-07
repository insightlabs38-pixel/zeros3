# LR247: file alignment recovers some late-slice gains, not all
32 modeled price cells, with 8,192 actual exact 4 KiB reconstructions and two base geometries priced per reconstruction. Only bounded pinned curl and nginx release slices were read; the tar parser is used only to find byte ranges. File-addressed references pay explicit serialized offset and length costs.

- **Where it helps:** later nginx's 4 KiB target falls 692,074→101,684 B compared with blind relative anchors (−85%). At a 16 KiB base layout, however, a cold read still costs 11,779 B p95 vs 10,013 B for relative anchors and 2,655 B for no reference. Later curl 4 KiB sees −36% vs relative, with a smaller but still material cold penalty.
- **Where it hurts:** early curl 4 KiB already lines up: target goes 49,727→167,224 B with file-relative anchoring. Early nginx 16 KiB target likewise worsens. Target sizes do not justify making either address strategy the default.
- Both strategies can be useful candidates; [LR248](../LR248/PLAN.md) will let an independent frame win when neither fits its cold-byte cap. No production or service claim. [Input/recipe boundaries](PLAN.md).
