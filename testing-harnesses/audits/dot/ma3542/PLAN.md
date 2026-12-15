# Expiry backlog priority versus locked scan effort
The actual policy selects the first 128 eligible uploads
in Go map iteration order. Compare it against oldest-first over
a 512-eligible probe and exact bounded top-128, solely in a test
fixture. Dense, foreign-heavy and below-cap controls check strict
UTC eligibility, no duplicates, capacity and independent sorted
oracle equality. Record lock scan time, genuinely overdue uploads
and logical part bytes of the selected set. The synthetic age/size
correlation is a stress input, not measured physical reclaim.
An unmaintained oldest-first map may lengthen namespace lock
hold badly; no selection order/default is changed.
