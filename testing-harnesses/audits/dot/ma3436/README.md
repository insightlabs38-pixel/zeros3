# MA3436: avoid a stranded architecture phase after a cold restore
The phase receipt alone did not recreate a deleted executable. An
incomplete gate could accept the old successful build output then
fail its executable check forever. Resume now binds reusable
architecture output to the exact file hash. If the file is missing
or mismatched, save the old receipt and regenerate only that output,
not previously verified focused/race phases. Completed stages remain
unchanged. The standalone proof exercises real shell receipt handling.
