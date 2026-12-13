# MA2847: word decoder does not clear the applied placebo

The stock and placebo arms are literally the same executable and
implementation. The third used the compatible word decode, while
keeping exactly the same native files, tests and proof. Across 144
full reloads and 144 signed range checks, every pack identity and
payload matched. Allocation was unchanged.

| Real inventory | Placebo / stock CPU | Word / stock CPU |
|---|---:|---:|
| 192 sealed packs | 1.035× | 1.251× |
| 2,048 sealed packs | 0.906× | 0.899× |

The apparent large-inventory gain is almost exactly the identical
path's gain; on small inventories the candidate regressed by paired
median. This is stronger evidence than the isolated locator kernel
for release decisions. **Hold the word rewrite.** It changed
neither file layout nor verification in the trial. [Paired evidence](raw/summary.json).
