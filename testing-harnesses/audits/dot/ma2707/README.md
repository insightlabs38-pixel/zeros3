# MA2707: qualify the combined bundle export improvements

Apply `bundle-export-scratch-dispatch-sort-addon.patch` to the sealed
MA2700 bundle engine `c46912a3a8a9f8f4167c541cac37f62c09b258c4`.
Result `1cf4fcae4bfa30992362616dea8d27a5a8d2c357`.

Three previously tested export changes compose with zero fuzz:
MA2693 typed rows and reusable private scratch, MA2697 lazy independent
record compressors, and MA2706 guarded in-place digest sorting. No
change to bundle format, counters or record order. The source stamp
and map were regenerated; producer closure checksums are identical.

No whole-CLI timing claim follows from the individual experiments.
MA2708 uses these exact built executables and alternates real full
and thin-delta CLI exports against the previous bundle stack.

Twelve focused and nine race checks passed, along with both Linux
builds. Focus includes exact exports, interrupted import and the
million-record delta merge control.
