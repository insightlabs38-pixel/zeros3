# MA4214: standalone executable-checkpoint proof

All ten inert cases passed. Three real SIGKILL cuts (before log rename,
artifact proof, or phase marker) reused the validated executable and did
not rerun its producer. A cut before the journal, changed inputs,
missing/tampered executable, and a failed child required a retry or
refused. A successful command that did not refresh preexisting output
was refused. Older complete paired receipts still reused. No proof of
power-loss persistence or real compiler resume. Live harness unchanged.
