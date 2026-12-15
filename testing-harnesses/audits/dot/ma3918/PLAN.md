# MA3918: scale-check exact victim selection on allocated disk blocks
The nine-pack MA3908 exact subset recovered actual extra bytes in
three crossover cells. Reprice the same inputs at 1x, 8x and 32x
record sizes so larger inputs go through real CDC and potentially
different locators. Record filesystem allocated blocks separately
from pack file logical lengths and writer bytes. Preserve no-higher
stage guard, bounded source budgets, exact survivors and deep reopen.
Measure selector itself on all matched cases including ties, so
an experimental slow no-win tail is visible. Fixture scale control
only; no production recommendation from synthetic placement.
