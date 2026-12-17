# MA4624: build the next backup-root slice once on insertion
MA4596 found a real allocation step for insertion, but no comparable
removal allocation win. Carry only exact single-copy insertion into
backup create. The existing general generation copy, release custody,
registry validation and wire do not change. Require old-set invariance,
signed current-owner backup creation/recovery, race and both builds.
