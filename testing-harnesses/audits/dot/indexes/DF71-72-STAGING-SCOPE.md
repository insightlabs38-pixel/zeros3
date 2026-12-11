# Hold MA1400 and MA1403: staging scope correction

The descriptor option in the historical MA1400 and MA1403 patches checks `packEncoding.isolate`. Offline repack and online maintenance both set that bit to control how unreadable source records are isolated. It is not an offline-mode marker. The earlier qualified normal/race/crash receipts remain valid for the cases they exercised, but they did not establish the reported online exclusion.

Do not apply either historical descriptor patch. The memory-only MA1396 and MA1401 do not use this guard and are unaffected. [MA1411](../MA1411/RESULT.md) is the corrected standalone combined patch. It sets a dedicated offline marker only in `Store.repack`, reachable from both exclusive direct repack and offline authority archive placement. Live maintenance leaves it false even with a nil checkpoint. [MA1412](../MA1412/RESULT.md) is the qualified descriptor-only replacement. No production branch was changed by the audit.

[MA1414 runtime control](../MA1414/RESULT.md) observed a worker-local handle set in all 156 offline worker-state initializations and zero of 62 live-online initializations. Both branches actually rewrote packs and independently verified after reopening.
