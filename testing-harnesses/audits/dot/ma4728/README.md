# MA4728 complete: clean scratch patch reads real signed remote records

The MA4724 patch was applied against pristine DF121/122 and its exact
engine blob verified. Starting after reopen, both ordinary and race
committed three objects in one signed same-store fork batch and
fetched exactly 3,883,726 bytes from the in-process managed remote
during commit. Ordinary used 22 GETs and race used 23. Exact signed
destination bodies matched, followed by successful deep verification.

This is correctness through the offloaded packed-record path, not a
claim about WAN speed or improved remote byte counts. The ordinary
receipt was retained when the first race fixture ran out of tmpfs.
The successful race used an independently hashed executable with
its fixtures explicitly on ext4.
