# MA3448: whole reopen after a real contiguous journal loss
At 4,096 authenticated actual units, exact-size reservation for the
already checked contiguous redo write reduced owner-open cumulative
allocation from 12.09 to 10.53 MB (three matched pairs all lower).
No different encoded file, sync sequence, or object bytes. Normal
and race verified original journal bytes, exact replay count and
16 signed samples per reopen.

Elapsed timing is not qualified. The 128-unit group cannot enter
the reserve branch, but it showed a large wall-time imbalance
anyway. MA3452 checks process CPU, actual branch counts and two
identical A/A controls after syncing the input fixture. No default
or unbiased timing claim from this run.
