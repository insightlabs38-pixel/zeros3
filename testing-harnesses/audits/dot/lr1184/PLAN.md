# LR1184: cheap exact sizing for already-verified descriptor lengths

Compact writer currently calls strconv.AppendInt in the sizing pass,
then again to emit. Compare a branch ladder and a checked log2-derived
digit count, keeping actual emitted bytes, output capacity and bounds
identical. Verify all decimal transitions and sampled positive int64
values, and test a CDC-shaped mix, extreme digit ranges and nonuniform
low lengths. Use duplicate controls. Prefer no change unless the
whole sizing+emission loop benefits. This is a scalar experiment, not
a native signed result or a change to object/chunk semantics.
