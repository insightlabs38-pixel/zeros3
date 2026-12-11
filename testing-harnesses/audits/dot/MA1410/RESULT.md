# MA1410: qualified index-sized pack verification scratch

Standalone against DF71/72 `7f46a23d99a45afe261c205eeb7067023cfeaf32`. After validating the pack index, size the input buffer to the largest stored payload and the decoded buffer to the largest coded logical payload in that pack. No trust or error condition changes. Every record header, independent proof and full body checksum remain checked.

18 focused normal/race tests included real small/large proofs, blocked and dictionary layouts, an existing rejected staged-pack case and exact ordinary pack builds. Both targeted recovery checks and both Linux builds passed. Producer keys unchanged and zero-fuzz source SHA-256 `0c5207ff8ba81c9c4689308beb32a8cccd1ba25122542d6c3a38a3dc80034c6d`.

[MA1405](../MA1405/RESULT.md) measured 6.50→1.77 MB allocation in a nine-pack small-record verification, with unchanged proof semantics. Short/large controls and the exploratory borrowed-window alternative are reported separately. This patch is independent of the offline-descriptor scope correction and does not alter publication strategy.
