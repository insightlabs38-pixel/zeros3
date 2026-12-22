# DF131 ideas (beyond this mission), ranked by expected effect and evidence

1. **Programs in sections.** An LZRC program must be decoded from its start: a 4 KiB read at depth 2 decodes 40-90 KB of stored programs for a few
   dozen operations. Restart points inside a unit (or 32 KiB units for bases that many deltas use) would cut the first small read of deep
   bodies by up to 4x. It costs density (adaptive models restart) and a format fence; a planner price would have to decide where.
2. **Base layout by use.** Windows of one ELF draw on units all over its base because functions moved. Encoding a much used base delta in the order its
   dependents read it would let one decode serve one window. Evidence: 1731 unit decodes against 1512 distinct ones with 48 MiB kept, 3119 without.
3. **Replay price that knows repeats.** With windows a replayed body costs its replay once per region while it is warm. A planner that sees
   request history could admit canonical bodies for skewed readers, which it now rejects at full replay price per read.
