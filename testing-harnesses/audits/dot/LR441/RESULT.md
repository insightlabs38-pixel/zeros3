# LR441: the rewrite cost of "better" sampling

Hosted replay of signed/native physical allocation receipts, not a new
benchmark. Keep the eight designed LR436 cases, two joined-content
LR437 cases, and eight multi-object LR438 cases separate. The same forced
repack oracle does not have to be an economical choice.

| Cohort | Change vs existing prefix | Allocated pack bytes additionally reclaimed | Additional pack writes | Probe bytes saved |
|---|---|---:|---:|---:|
| Designed shapes | Three centers | 2,289,664 | −2,291,974 | 2,539,382 |
| Two joined-content placements | Three centers | 3,346,432 | 5,784,677 | 417,044 |
| Multi-object holdout | Three centers | 5,648,384 | 11,162,465 | 1,434,035 |
| Multi-object holdout | Wider dispersion | 8,900,608 | 16,919,558 | 5,327,864 |

On the final holdout, wider dispersion therefore writes 1.90 additional
engine pack bytes per additional allocated byte reclaimed (before valuing
the reduced probe activity). Its low exact-decision error count alone
understates the work it caused. Even useful false-negative reversals cost
new writes; a neutral policy should evaluate duration of retained savings,
available capacity, batch rewrite budget and service interference separately.
The rows are not traffic shares, not disk firmware WAF, and not an argument
for a universal conversion factor. No policy default selected.
