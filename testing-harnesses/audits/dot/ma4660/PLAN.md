# MA4660: use the native writer's frame size for ext4 pack caps

MA4646's exact fixed-width rows used pack v2, but the byte-budget
test's conservative cap priced the older record header. Use the
engine's existing newPackRecordBytes accessor for this scratch
model. Run two fresh stores with actual v1/v2 writers, verify each
written logical length against the planned body+index+footer length,
and compare real allocated blocks and exact records on the same
tiny/mixed corpus. No engine planner changes.
