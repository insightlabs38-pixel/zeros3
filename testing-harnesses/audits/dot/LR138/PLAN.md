# LR138: Bundle many small sealed segments without changing their bytes
Read primary file packing and durability work. Compare authenticated native
segment byte strings loose and packed (4, 12 or 64 per file) with the same
descriptor. Separate full sequential hash, scatter, full index/trailer proof,
advised-cold and warm and worker counts. Use true allocated sectors and verify
survivors on scratch copies after aligned whole-block hole punching. Keep all
work offline; model expiration as reachability, not an authorization to
discard supported sealed history. No engine or format change.
