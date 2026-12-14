# LR820 · Hold history-guided lifetime placement on independent seeds

Using an EWMA of real update gaps, with at least two updates and
recent activity, activated 11–12 splits per cohort. The six new
seeds preserved exact independent replay and zero final tombs.
Stable-hot active copying fell 2.4–2.5% at a 2.1–2.3% modeled
space cost. Uniform copied 1.6% more; rotating-hot copied
0.1–0.8% more and kept 2.2% more space. Idle tail behavior did
not reverse the result.

The oracle gap from LR819 remains: more aggressive placement
did not yield a robust online win, even though it activated.
Do not adopt or port this classifier. A deployment-derived
family or lifecycle signal and an amortized check against
measured copy cost are needed before revisiting it.
Reproduce with `node lr820/model.js`.
