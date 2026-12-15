# MA3323: Borrowing ordered history helps keep-last, not arbitrary age

At 360,000 rows, isolated selection median of three ordinary
repeats: stock keep-only 3.73/3.66 ms with 2,883,584 B
allocated versus 2.89 ms and zero allocation when borrowing
only a sorted keep-last prefix. Unsorted input takes the
original sort. No whole-prune elapsed effect is implied.

The broader cutoff policy removed the copy when eligible rows
formed one run or no run, but elapsed was mixed. Scattered age
eligibility allocated 3.54 MB vs 2.88 MB and took 8.21 ms vs
6.69/7.63 ms. Keep the broad cutoff policy out.

12,800 independent shape/variant comparisons kept exact
order and immutable input. Actual native plan/checkpoint and
snapshot cases matched normal/race. [MA3330](../ma3330/PLAN.md)
separately prices fully protected keys and deliberately
near-sorted fallbacks before any clean patch.

[Normal](raw/focus.log) · [Race](raw/race.log)
