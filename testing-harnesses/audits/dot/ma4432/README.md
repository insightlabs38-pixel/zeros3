# MA4432: immutable snapshot pointer during active dirty flips
Exact old and trial redo maps over actual locator rows, same pointer,
reconstructed pointer, appended pack, existing transients, and retirement
fallback in ordinary and race. Padded 32,768-slot metadata control
trained on a real tiny locator isolates the stock pack-prefix walk:
~3.7 ms vs ~0.03 ms per 32 dirty-set calls, equal ~4 KB allocation.
No whole-maintenance timing claim. Stage can be composed separately.
