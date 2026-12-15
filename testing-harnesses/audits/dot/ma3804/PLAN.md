# MA3804: avoid copying sole Git compressed spans on replay
The native Git writer emits one zlib stream component per entry. The
reader materializes each verified component and then duplicates it into a
concatenation buffer, even when there is nothing to concatenate.
Price borrowing only the sole immutable component until the synchronous
write, with the existing 64 MiB acceptance bound and digest preserved.
Price header and OFS scratch separately and test the composition.
Use MA3790's strict Git-verified real archived packs (with/without deltas),
the immutable eight legacy SHA-1/SHA-256 fixture rows and existing write
boundary checks. Exercise full engine reconstruction, independent trailer
hash and actual exact comparison. No producer, feature, or storage claim.
