# MA4588: qualify shorter owned backup paths, not a new inventory grammar
Carry the isolated MA4574 candidate forward as a separate one-stamp
patch. Preserve SHA/size, exact error rejection grammar, path ordering
and all callers' reader guarantees. Verify the actual source-name
ownership fixture and signed DF119 backup and resumable restore
normal/race, plus both Linux targets. Do not compose into other changes.
