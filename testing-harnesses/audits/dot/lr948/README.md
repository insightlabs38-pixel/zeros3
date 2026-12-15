# LR948: ceiling for specializing mixed OFS Git packs
With exclusively offset-based deltas, the existing Resolve prepass knows
which full roots have children. A leaf may theoretically stream verified
bytes into its canonical object-ID hash as in MA3848. REF uses an object
ID first established by inflate and hash; do not classify REF with this
shortcut or add another verification pass just to select leaves.

Independent Git strict index and verify-pack show that the actual cost
opportunity in these mixed native packs is narrow: four of eight Go
roots are eligible but carry only 135,149 of 5,477,356 root plaintext
bytes (2.47%); seven of fifteen zlib roots carry 2,666 of 410,121 (0.65%).
Neither number is a measured allocation or a general bound on workload.
They are the materialized plaintext bytes currently attributable to
roots whose payload a delta child does not need, before accounting
for inflater scratch and branch costs. Stay with the clean no-delta
qualification. Only reopen mixed OFS if a real second corpus has a
large share of bytes in independent full roots.
