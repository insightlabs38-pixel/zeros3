# MA3342: Check competing deadlines on the exact MA3337 patch

Use real loose objects and a genuine young staging file to
exercise both orderings: the actual current idle snapshot
must keep the temporary-file deadline when it is earlier,
and the payable loose-cohort deadline when it is earlier.
Both files and object bytes remain exact before either due.
Run normal/race with the existing staging age rule test.
No new patch or policy change.
