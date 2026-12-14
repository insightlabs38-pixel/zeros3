# MA3235: Bounded partition outside the first-page upload lock

The previously tested fixed selection heap either increased writer
lock tails or gave ambiguous scheduling data. For only large flat,
unfiltered first pages, try in-place order selection after releasing
the identical roster snapshot. Keep K+1 exact lowest compound keys,
then sort only those rows. Use a cumulative partition-work cap with
fallback to typed sort, not an unbounded quickselect. No persistent
roster memory or lock hold changes. Verify exact signed pages and
sorted, reverse, duplicate and many-tenant controls; retain a duplicate full-sort timing arm. Do not select a
default unless actual signed foreground writers later benefit.
