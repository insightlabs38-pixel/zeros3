# MA451: inner bitwriter sizing selected on the isolated DF49 chain

Use [inner.patch](patches/inner.patch) alone; do not add the outer final-copy shortcut. On the exact DF48 tested path, the authentic zlib holdout, mixed/raw frame seam and silent-corruption tests, GF7 authority, focused race, Go vet, and standalone single-file build passed. No wire or stock protected branch change.

The same unchanged diff applies cleanly to the qualified DF49 overlay. Applying it changes exact source SHA from `a3412374df18b4fb4f17682af6703546f53808e20981d2ed822459df71530302` to `65be1c2999e2aca494b4ae396ad19ea10fe0f4974e4ec3e404e5b0b166e2f249`. On DF49, exact native served/range tests passed for the original Lua/nginx and zlib holdout, as did the native GF7, frame seek, and DF45 producer-identity checks. Go vet passed on this forwarded source. These forward receipts are exactness gates, not a new forward A/B timing claim.

Selected for the **isolated audit overlay**, not merged to development. The matching speed/allocation experiment is in [MA451](README.md), and [DF49 chain instructions](../RECENT_DF49.md) explain reconstruction.
