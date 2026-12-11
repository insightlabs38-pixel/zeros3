# LR554 | Catalog family separation trades more packs for fewer churn writes

Same native 128 KiB signed-object panel as LR553's churn case, now with a separate initial pack for each catalog family as well as known release-epoch boundaries. All 372 complete signed survivor parts and resulting packs verify.

| Prior releases kept | Period mixed writes | Epoch-only writes | Epoch plus catalog family writes | Final packs, mixed / epoch / family |
|---|---:|---:|---:|---:|
| 0 | 2,246,214 | 6,453,822 | 142,342 | 2 / 2 / 5 |
| 1 | 2,245,766 | 142,342 | 142,342 | 3 / 4 / 7 |

Without retention, extra family boundaries recover the write savings at the cost of three additional packs. With one prior release kept, they create three more packs than epoch-only without a write benefit. Differences in final allocated bytes are within 20 KiB. Every layout read 62 manifest records and 66 packed body runs of the same byte totals (8,078,423 body file bytes). More packs still raised the distinct manifest packs touched from two to four, so the steady trace doesn't prove unchanged descriptor or tail cost.

This is a conditional placement trade, not a new default or SSD WAF claim. LR555 measures cumulative writes across multiple stock repack cycles and actual version reversals.
