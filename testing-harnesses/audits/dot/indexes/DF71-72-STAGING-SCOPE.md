# Hold MA1400 and MA1403: staging scope correction

The descriptor option in the historical MA1400 and MA1403 patches checks `packEncoding.isolate`. Offline repack and online maintenance both set that bit to control how unreadable source records are isolated. It is not an offline-mode marker. The earlier qualified normal/race/crash receipts remain valid for the cases they exercised, but they did not establish the reported online exclusion.

Do not apply either historical descriptor patch. The memory-only MA1396 and MA1401 do not use this guard and are unaffected. The replacement will use a dedicated flag set only by the offline repack caller, with explicit online controls. No production branch was changed by the audit.
