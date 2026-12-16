# MA4240: recover the current native frontier without rerunning tests

Regenerated 27 exact Go inputs across the current stage dependency
closure: 16 new files plus 11 earlier prerequisites. The new receipts
cover MA4212, MA4216, MA4220, MA4222, MA4224 and MA4226. Ordinary and
race receipt hashes were checked before signing the expected-input
list; the stamped engine images are reconstructed from their saved
patches, not restamped or rerun. Public-format fixture acquisition
remains separate and no compiler/test is invoked.

From the audit workspace, with pinned source and toolchain:
```
python3 ma4240/restore.py ma4216 ma4220 ma4222 ma4224 ma4226
```
Verification runs in temporary scratch only. Add `--restore-missing`
only after the serial native writer finishes. It checks the lock and
every success marker, refuses conflicting local inputs and restores
missing regular files by hash; an existing exact named stock-test
peer is allowed. The live-lock refusal was exercised during MA4230;
no existing inputs were removed or modified. Use this with the
published phase receipts to resume, not to repeat already proven work.
