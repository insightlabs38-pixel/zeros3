# MA4694: clean deferred chunk descriptor for same-store fork

After MA4680 normal/race succeeds, independently stamp one patch
against DF121/122. Keep the authenticated compact source manifest until
the existing destination decision requires chunk references; return
existing outcomes for equivalent IfUnchanged, address failures, and
known conflict. No change to snapshot reads, publication identity,
budget, verification, journaling or retry semantics. Compare the
clean method with a test-only alias of the pristine stock method on
big and small objects, and run the actual signed DF121 lifecycle +
existing DF100/FB02 snapshot controls in both modes. Build both Linux
targets and verify the exact inverse. Do not stack producer stamps.
