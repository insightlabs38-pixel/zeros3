# Audit branch recovery check

The local recovery can be internally consistent even when
an expected file wasn't included in a commit. Independently
verify the immutable Git tree behind the audit's manifest.
Use `python3 run-tools/verify-audit-remote-overlay.py COMMIT`
from the audit root with the local overlay from COMMIT. The
tool reads GitHub metadata only, pins tree hashes, rejects
truncated responses and compares each direct current-stage
blob listed by that manifest.

Witness `d1a65eac3835521be4b03843dccab32c21a8d20a`: 47,545 tree
blobs, 1,994 current direct overlay entries checked, zero
differences. This is independent of local two-shard hash
rehearsal; neither check runs tests nor writes any repository.
