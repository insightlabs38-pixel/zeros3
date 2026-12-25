# Independent native patch #266: compact scope import preflight
Exact DF187. One compact ordinal/from-live descriptor per changed key after complete original conflict checking. Emit the same transitions in original order into the same durable scopeBatch groups, retain existing validation and post-group hook, count changed keys without a second seen map. No journal or archive wire change.
Actual native scope capture, offline archive import and deep verification, 4,097 keys and 13,472 transitions including 9,375 version publications. Fresh plan allocation 1,972,792 to 294,088 B (85.1% reduction); retained plan 466,944 to 81,920 B (82.5%). Resumed 160 remaining transitions, conflicts and idempotent zero steps agree with stock. Final paired elapsed time mixed, especially resumed. Pinned DF187 Scope/Continue/Odd/LargeGroup/Align and DF158Rows normal + race, focused full reference and producer identity passed; exact no-fuzz replay passed. No whole import performance claim or combined qualification.


Exact original historical artifact sha256: bc40695216a99bcbfa78ef45952cebf5d7596b036881a6134c9e0f1ad3541ddf. Independent study or checkpoint; not a cumulative patch.
