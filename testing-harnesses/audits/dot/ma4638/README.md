# MA4638: real signed release retry at the 4,096-entry cap

Pristine DF119/120 and the exact MA4620 engine each made two managed
backups against a signed local ZeroS3 server. A normal owner registry
transaction seeded 4,096 valid tombstones with IDs later than the
chosen live root. Both arms successfully released that older root.
The other backup remained protected and fully verified.

Stock immediately dropped the just-released ID; two retries reported
that the backup was not listed. The candidate retained it and both
retries returned AlreadyReleased. No retry advanced the registry or
issued a registry PUT. Ordinary and race each verified this outcome
for normal return and for a helper requester exiting in a separate
process after the durable release, before its remaining cleanup.
That is a requester-loss test, not backend power-loss certification.

All four receipts apply to the signed test fixture at the actual cap.
The candidate code and both builds are preserved in MA4620.
