# MA1184: validate same-output binary offload planning

Clean patch of the offload's native scan and pack-summary inputs only.
The original observer, eligibility, upload/verification, cache and
sidecar publication code stays unchanged. Compare old/new dry-run reports
on the exact mixed cold corpora, plus actual local S3 signed and existing
offload/read/recall proof in normal/race. Verify zero-fuzz and producer
keys. No networking to a public bucket and no implicit codec/pack change.
