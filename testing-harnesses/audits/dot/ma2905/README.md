# MA2905 · Hold lazy older-membership probing

Only deciding tombs use the outside-victim history check. Delaying
the check preserved exact signed reads and reports on genuine
24,000-record ext4 compaction: three groups, 230,400 copied bytes,
4,710,511 reclaimed bytes, unchanged group tree, and 96 exact
signed ranges. Both arms used raw scratch.

There was no allocation improvement, and median CPU and wall were
6.6% and 2.5% higher respectively (2/7 wins each). It remains a
small, profile-driven candidate for long real decision histories;
don't complicate the reclaim patch on this evidence. Reproduce with
`bash ma2905/run.sh`.
