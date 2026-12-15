# LR905: Price actual transactional publication duplication before seal

Continue [LR903](../lr903/PLAN.md) with an unmodified DF99/100
engine. From a real ext4 store, independently read authenticated
active units and exact copies of their frame bytes in visibility.log.
Measure encoded unit bytes, duplicated payload, batch width and
aggregate logical/allocated file bytes before/after sealing.
Compare singleton and naturally grouped producer schedules.

Copy the store at the active boundary and model loss of the unsynced
journal suffix after a separately acknowledged bucket creation.
Require exact recovery of every matching journal byte and object,
and no active recovery units after normal sealing. This is a torn-
persistence model, not a power-loss claim and not a proposed layout.
No performance claim from count alone; group size depends on observed
writer schedule.

After seal, independently enumerate pack indexes and authenticate
every retained unit from the physical sealed data. Keep that count
separate from the zero units eligible for active redo.
