# DF109 ideas (future, not assigned work)

- Planner calibration for normalized streams (DF116's optimizer): on held-out terraform the planner prices
  raw windowed deltas at 1.17x what publication realizes and normalized-stream deltas at about 1.06x, so a
  plan it scores better can realize worse. A realized/planned correction per codec path, measured by apply,
  would let the existing objective choose correctly without exe-specific rules.
- Go type data (`.rodata` runtime._type/name records hold int32 offsets into the types section) is the
  largest remaining literal class after `.text` on both dev and held-out pairs; a column coding like the
  function table's is the natural next step, gated on a type-section layout check like the pcln one.
- Non-Go native images (C/C++/Rust): units could come from `.symtab` or `.eh_frame` FDE ranges and
  section-relative operands need no units at all. Needs an authentic multi-version non-Go corpus first;
  today such images are refused before normalization and take the generic delta path.
