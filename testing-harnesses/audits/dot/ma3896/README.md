# MA3896: wide-only typed CAR index sort and owned scratch
At 4,096 records and above, sort typed index rows by the same complete
emitted key: multihash, width, digest and offset. A comparator tie
has identical emitted bytes. The nonowning API still copies; only the
two native callers with fresh mutable index rows can surrender the
temporary array. Small indexes use the existing stable sort and copy.
Index bytes, parser and format are unchanged.

Independent stock comparison passed at 24, 4,095, 4,096 and 65,536 rows
for both codecs, including exact ties and caller ownership. Three real
public signed fixtures and one 4,608-reference derived-v2 signed fixture
served exact clips and whole native bytes in ordinary and race. The
producer check, both Linux builds and exact patch inverse are standalone
gates. This is not a prevalence or signed endpoint performance result.

Independent MA3876 measured wide 65,536 sorted-only 85.83→27.75 ms
and multihash 83.42→28.44 ms, 7/7 within each, and ~2.62 MB less
allocation. It is not a reason to change smaller indexes or adopt
the separate digest-borrow experiment.
