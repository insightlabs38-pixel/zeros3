# MA3313: Recover only the active integrated-owner frontier

The new [coordinator](../run-tools/resume-df99100-current.sh)
attests and restores the DF99/100 root if needed, then resumes
only its unfinished stages. The old coordinator remains available
for DF97/98. The latest-owner recovery mode uses the same exact
Git blob checks and explicitly retains necessary earlier helpers,
not every completed older report or optional receipt.

[Check receipt](raw/current-owner-check.log) verified 618 exact
files at the pinned checkpoint without replacing inputs. No
audit test was repeated by this check. Original files and
receipts remain available on the audit branch.
