# MA4264: recover the newer validated engines and test inputs byte-for-byte

Rebuilds 19 additional exact inputs for MA4230, MA4236, MA4238,
MA4244 and MA4252. Verifies the earlier inputs using MA4228/MA4240,
uses the saved stamped patch for MA4244, and checks each new Go file
against the preserved SHA-256 of ordinary/race-qualified inputs.
No test suite, producer re-stamp or compiler execution is involved.

From the audit workspace:
```
python3 ma4264/restore.py ma4230 ma4238 ma4244 ma4252
```
Add `--restore-missing` only after the native lock releases.
It installs verified new-generation inputs only and refuses symlinks
or conflicting bytes. Use MA4240 separately to install its older
verified prerequisites when needed. The live-lock refusal was
exercised while MA4250 was active. No inputs were removed in the
verification run.
