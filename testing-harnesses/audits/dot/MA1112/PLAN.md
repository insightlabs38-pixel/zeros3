# MA1112: clean native SST typed range memo (staged)

Port the validated MA866 typed range adapter onto integrated DF65/66, add only the digest-bound typed memo through the existing read cache. Keep proof/Verify, uncached callers, whole replay, sparse/dense prefixes and generic budgeting separate. Charge the raw backing and actual typed capacities with cushion. Qualify actual signed native SST ranges, scope boundary compatibility and strict producer identity. Publish only if exact and race-clean.
