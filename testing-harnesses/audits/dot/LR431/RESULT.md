# LR431: larger metadata budgets can make the same read trace worse

14,400 exact signed responses on the identical native metadata-only fixture, no decoded windows, no fallback, deep Verify. Five capacities from 3 to 4 MiB; four independent ordinary-binary arms for stock quarter-budget admission, a 768 KiB maximum on typed structures only, verified wrappers only, or both. Replayed across four counterbalanced rounds.

- **Stock 3 MiB:** 36 typed put refusals; Parquet/SST/root hits 51/17/60. **Stock 3.25 and 3.5 MiB:** zero typed refusals, 108 typed puts, and **zero hits in all three roles**. Both wide SST recipes cost 807,720 B each, crossing the quarter-cap threshold when capacity moves from 3 MiB (786,432 B) to 3.25 MiB (851,968 B). All fit as individual entries but not as a repeated working set.
- **Cap typed entries only** at 3.25/3.5 MiB restored Parquet/SST/root hits to 51/17/60, with allocation 0.687/0.671× stock. The wrapper-only cap affected neither decisions nor hits on this trace. At 4 MiB, the typed cap **hurt**: SST hits 51→17, median allocation 1.829×. At 3.75 MiB, it raises root/Parquet hits but drops SST hits and raises allocation 1.202×. Do not promote the fixed cap.
- **Next concrete target:** both wide SST typed recipes hold 65,536 full 64-bit trailer values (524,288 B, 65% of their charge). Their already-encoded recipe bytes are only ~199–208 kB. MA1148 tests compact in-memory trailers without touching the stored format; the census is in the receipt. Generated inputs are explicitly writer fixtures, not global coverage.
 
This is a threshold-dependent admission reversal on a native trace, not proof of a pure FIFO capacity anomaly when the admitted set is held fixed.
