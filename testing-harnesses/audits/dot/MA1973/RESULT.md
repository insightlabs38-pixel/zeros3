# MA1973: Reuse complete consecutive manifest vectors in export planning

The normal manifest validation still runs for every UUID.
For an exactly equal previously validated chunk vector,
avoid appending repeated dependency rows. Count every
occurrence against the original global bound. Verify exact
descriptor bytes, referenced manifests, sorted inventory,
lengths and occurrence totals.

| Store-produced fixture | Stock / reused allocated MB | Stock / reused CPU ms |
|---|---:|---:|
| 730 grouped copies of base | 58.63 / 32.74 | 87.88 / 39.40 |
| 730 grouped copies of target | 60.54 / 34.68 | 98.32 / 44.78 |
| Copies alternating between two roots | 59.61 / 59.61 | 84.48 / 98.47 |

Five rotated repeats. This reduces temporary allocation as
well as retained capacity in the grouped case, unlike simply
detaching the final backing array. The control deliberately
interleaves vectors and shows that a one-entry cache does
not help there. A bounded two-vector control is separate.
