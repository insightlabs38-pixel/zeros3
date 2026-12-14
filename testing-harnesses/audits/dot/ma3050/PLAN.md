# MA3050 · Diagonal-cache logical reset

The DF94 exact ring scans all eight slots even before most were filled
and clears the full struct after each copy. Test a bounded logical reset
and scan only live slots. Preserve the slot replacement order, allow
arbitrarily many insertions without integer overflow, and compare exact
ops in both matchers at every locality. Negative controls: full ring
and unrelated targets. Measure against paired A/A; don't confuse an
exact transformation with a demonstrated throughput gain.
