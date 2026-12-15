# MA3341: DF103-only recovery from a genuinely empty directory

The new recovery profile was tested outside the live audit
checkout. Starting with only three hash-checked bootstrap
files, it downloaded and verified 41 DF103 runtime inputs
from one immutable audit/dot checkpoint. The independent
check-only pass matched all 41 files, and the launcher parsed.
There was no DF99/100 source tree and no test was rerun.
The native DF103 root bucket remains a separate hydration step.

The full latest-owner recovery earlier restored 819 inputs
because it included the older pending queue. Use that broader
profile only when also resuming those older stages.

[Cold recovery receipt](raw/restore.log)
