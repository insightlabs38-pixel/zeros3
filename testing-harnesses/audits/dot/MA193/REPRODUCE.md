# MA193 reproduction
Begin at MA192 engine SHA-256
`7323ad09f4e2377a6e5c9db86a5f2fecff98fb4230a681269d85d1e376338977`.
The lab generator and four-way probe panel live in code/ from the active
checkpoint. Copy the MA192 minimal module and shim, run experiment.py
from a folder containing work/zeros3.go, and copy lab_*_test.go.txt as
Go test files into work. MA193_MODE=0/1/2/3 is baseline/one FD/map/slots.

Apply selected.patch to a separate exact baseline, not the lab. Copy
MA191 and MA192 ordinary tests plus ma193_ledger_test.go.txt
(candidate only). Use their native setup and the same two scratch
DF23 cache reset compatibility shims. Then run the regex in
raw/qualification.txt. The packaged receipts cover both previews.

For timing, build both standalone test executables and rotate
base/candidate/candidate/base. Use TestMA192RawProofPanel with
MA192_N=128/4096/32768/50000 and MA192_VARIANT set to each label.
Run TestMA191SealPanel with MA191_N=32768 for the full segment seal.
Use the same pinned P2/P4 mask per cell. No fixture data is uploaded.
