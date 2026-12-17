# MA4846: qualify bounded scratch for one catalog pass

Use one pristine engine and one clean producer stamp. Carry only the
scan-local scratch improvement from MA4840 after both ordinary and race
phases pass. No page digest sharing across requests, no change to the
order of refusals, no short changing file or response format admitted.
`readSnapshotSummary` is still a separate one-item read with unchanged
scratch behavior, and all other bounded hash callers retain old bounds.

Test concurrent signed lists on warm legacy, shared-page, and spread-page
rosters against typed reference responses, plus single summary results,
exact buffer bounds after shrinking reuse, all affected memo/GC/hash
regressions, focused authority-retire check, native race, and both Linux
builds. Forward and inverse must reconstruct exact bytes.
