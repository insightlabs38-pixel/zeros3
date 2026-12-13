# MA2851: clip the pack-signature column when inheriting old rows

MA2849's diagnostic append shares spare capacity only once per
snapshot. A separate retire-only successor resets that ownership
claim and already clips its descriptor slice. The companion column
must clip too; otherwise independent successors can overwrite the
spare portion of the same column even though their descriptor
slices are independent. This is a candidate issue, not an existing
ZeroS3 production defect.

Test sequential sibling appends from an older and retirement-only
successor, exact duplicate decisions, and native old-reader and
segment seal controls under race. Keep all full-ID/tier/live checks.
The MA2850 serial physical measurement is only a performance
diagnostic and cannot qualify the uncorrected lifetime model.
