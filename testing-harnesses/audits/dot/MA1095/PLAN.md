# MA1095: cumulative exact typed Parquet and Brotli/V2 replay (staged)

Apply independent MA1093 and MA1094 atop MA1085 with zero fuzz and regenerate only the engine stamp. The key holdout is actual PyArrow-written DataPageV2 + Brotli columns on the same pages, not separate V2 and Brotli fixtures. Qualify physical replay, signed range/whole after pack and reopen, per-kind producer identity, and race. Do not add isolated timing or allocation percentages together.
