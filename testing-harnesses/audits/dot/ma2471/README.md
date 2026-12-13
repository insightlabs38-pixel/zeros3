# MA2471: clean distinct-read planning shortcut

Apply only MA2465's exact no-repeat shortcut to the same read-only DF87 preview, retaining scheduling for all shared cases. Equivalence of every plan field and allocation evidence come from the method-specific stage. Verify zero-fuzz standalone patch reapplication and native whole-plan/report tests plus targeted race controls. Do not combine with MA2470 or claim an end-to-end timing change without testing the next frozen baseline.

## Result
Zero-fuzz patch reapplication produced candidate 9f4be8bd740a65a18eae95652c86acda9d818aa4. Five native focus tests and two target races passed. The pure exact method and wide disjoint allocation result are in MA2465. Keep independent of the separate MA2470 group/heap bundle until an explicitly composed candidate is qualified.
