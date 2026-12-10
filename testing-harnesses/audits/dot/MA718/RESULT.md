# MA718: reorder sorting and materialization for history-shaped overlays

Stock overlay extracted from closed DF62, compared with sorting only the pre-sized string key array and filling independently allocated blocks by lookup. No backing slab shared between blocks. Differential tests pass on empty, one row, boundary 191–193, and larger pointer/history cases, including exact epochs, keys, values and idempotence. Four micro repeats per cell, Go 1.27, two logical cores; allocated bytes and ns/op include sealing only, not creating input maps or living with later mutations.

Object shapes: alternate CPU 0.96–1.01x and allocated bytes 0.79–0.84x. Three-version history slices: CPU 0.57–0.66x and allocated bytes 0.68–0.71x, with equal allocation counts in this screen. Promising for first history snapshot and not evidence of general request gains. The native follow-up must handle real open/list/history snapshot and post-seal writes before selection. No engine diff or new default published.
