# MA2860 — Applied locator-prefix gate at complete native reopen

Follow MA2857's exact native bind signal into the actual Engine store
open/reload path. Keep stock binding for fewer than 4,096 pack files and
for empty persisted manifests. Use the identical source and data in
reversed timing pairs. Around reopen, compare actual pack directory
bytes, signed object ranges and deep verify. Measure table-building cost
as part of OpenStore. Reuse one true V2 inventory with both dense and
partial persisted manifests plus no runs, so bytes do not confound the
measurement. No reusable patch until clean, independent qualification.
