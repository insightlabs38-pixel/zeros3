# MA4228: restore generated inputs without repeating completed tests

A cloud snapshot may have the durable successful receipt but not the
generated source that downstream experiments use. Regenerate the inputs
from the pinned owner, checked-in audit generators and, for MA4198, its
already-stamped exact forward patch. Do **not** run a test, restamp,
rebuild an executable, or infer success from the regenerated source.

Verification reproduced all 13 exact input hashes across six stages
in a fresh temporary directory. Independent scratch tests proved missing
input install, exact no-op, refusal of conflicting regular content and
refusal of a dangling symlink. Working inputs and all test receipts
were unchanged; the active serial process was not affected.

After recovering pinned branch files and the Go toolchain:
```
python3 ma4228/restore.py ma4196 ma4204 ma4198 ma4208 ma4212 ma4218
python3 ma4228/restore.py --restore-missing ma4196 ma4204 ma4198 ma4208 ma4212 ma4218
```
Installation additionally requires the serial native lock, each exact
hash, and the existing successful stage marker. Only use it after
verifying the branch's durable manifest. Run the pinned fixture
acquisition separately if datasets are missing.
