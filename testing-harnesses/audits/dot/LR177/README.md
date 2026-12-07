# LR177: Bound the irreversible cost of restart cache decisions

**Do not default a history-only policy on the current evidence.** MA312's
physical-slot evidence avoids confusing a one-pass multi-page scan with
reuse, but in the 32 MiB delayed-return case it still raises misses from
3,505 to 4,887. Correct evidence identity is necessary, not sufficient.

[Zheng and Yang, Sep. 2026](https://arxiv.org/pdf/2609.30468) study repeated
scan cliffs and why a probationary queue that handles one scan need not
handle recurrence. [Tanvir and Kesidis, Oct. 2026](https://arxiv.org/pdf/2610.21035)
separate byte and object values and evaluate variable sizes. [Yang et al.,
SOSP 2023](https://www.pdl.cmu.edu/PDL-FTP/Storage/FIFOqueues-SOSP23.pdf#page=11)
give cheap short-history filtering and note the cost of requiring a second
request. [Wang and Buyya, Aug. 2026](https://arxiv.org/pdf/2608.01657) meter
admission cost across requests in a different (LLM) cache; the analogy is
budgeting churn, not importing their policy or results into storage.

Finite thought experiment: at a pivot two possible futures have identical
observed histories. Next, either all old or all new pages are requested
once, with no prefetch before that choice. With retained old/new amounts x
and y, capacity C, and demand totals a and b, the worse next-wave miss count
is max(a−x,b−y) ≥ ceil((a+b−C)/2). Whole-file granularity can strengthen it.

| Geometry / page budget | Old/new oracle misses | Best worst-wave misses | Half-byte greedy worst |
|---|---:|---:|---:|
| Equal groups / 32 | 0 / 0 | 16 | 16 |
| Reversed sizes / 32 | 4 / 4 | 20 | 24 |
| Large old object / 32 | 0 / 0 | 25 | 25 |
| Large old object / 48 | 0 / 0 | 12 | 25 |

25 exhaustive cells, up to 65,536 resident-set pairs per cell. The model
grants an oracle much stronger placement power than the native cache and
counts only the next wave; it is not an estimate of end-to-end miss ratios.
Future policy work needs measured miss costs and a bound on bytes displaced
from an inherited generation, with returning old data as a frozen holdout.
