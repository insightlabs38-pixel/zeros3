# Native virtual validity constants separate from physical masks

Exact 4760-only dependency. Reuse original numeric-constant source grammar, explicitly handle the validity child statistics (all-null/all-valid), and preserve nonconstant sidecars for their actual codec instead of inferring nullable data from scalar flags. Actual original old/new 4758 sources: 28 constant validity descriptors, two entirely-null, two mixed-null Roaring sidecars explicitly not fabricated as constants. Extracted native pass; full owner conditional. No cumulative patch.
