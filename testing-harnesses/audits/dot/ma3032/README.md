# MA3032 · Format payload truncation diagnostics only on error

The full and delta readers still perform the same exact read.
Avoid formatting the successful payload's digest into an error
label. EOF and short-read messages are exact; other I/O errors
are passed through. No payload, validation or transport changes.

Mostly unique full verification allocated 24.26→22.93 MB
(−5.5% in all six pairs) and paired CPU 0.890× versus A/A
1.005×. Shared and delta changes were smaller or tracked A/A;
do not claim a general speedup. All 72 verifier reports and
seven partial/complete/non-EOF cases matched; the import
format and full/delta restore oracles passed.
