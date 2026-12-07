# MA245 complete: skipping known equal prefix in page ordering

**No selected patch.** Native ZMP1 keys begin with the already-known prefix of the previous key. Comparing new and old suffixes is equivalent to rebuilding and comparing entire keys. Checked suffixes before or after materializing the owned key, without weakening the order, length bounds or error checks. Duplicate stock and duplicate early-check controls distinguish timing noise from the mechanism.

175 comparisons with exact decoded rows, plus 10,872 routine truncated/mutated pages and separate scratch ownership checks. Git paired ratios early .996×, late .963×, stock clone .987×. On long-prefix keys early .994× and late .970×, against 1.042× stock clone. Dictionary results were noisy, including 1.429× for stock/stock. No material allocation change on accepted rows. The early check could skip allocating one rejected key, not enough to justify a separate source change.

This does not show that prefix work is irrelevant in general: MA244 eliminated redundant ownership work with a measurable result. It shows that the short remaining comparison does not clear timing noise once row objects and scans are included. Leave both alternatives and exact checks in the lab.
