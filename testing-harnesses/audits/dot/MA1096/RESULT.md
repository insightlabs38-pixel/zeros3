# MA1096: typed recipe hits through the actual signed serving path

Existing digest-bound derived read cache, lab-only adapter, exact ranges and cache charge receipts. 768 signed GETs through a local server and the same checks run under race, plus a Verify guard that does not borrow from the serving cache.

At an 8 MiB shared budget, the one-wide trace hit 31/32 and cut process CPU 56–70% across the three paired batches. The four-object mix hit 28/32, cut CPU 19–30%, and held 3.06 MB typed / 4.44 MB total charge. The 2 MiB shared control's per-entry cap rejects every wide recipe; that control also changes general-cache sizing and pays reflective sizing on misses, so do not interpret its timing as the standalone cost of the cap. No default production cache or generic limit change.
