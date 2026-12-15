# MA3864: clean stateless width calculation for CAR geometry
Replace only the three varint-size computations in CAR geometry with
a bit-length calculation. The emitted varints and bytes are unchanged.
No retained state, trailer memo choice, format or checked limits change.

Ordinary and race exercised zero and width boundaries through MaxUint64,
small and wide v1/v2 controls, exact clips and whole geometry, and
three public signed CAR fixtures. The candidate used an independent
producer stamp. Both Linux builds and exact inverse are recorded by
the runner.

Independent MA3836 priced the width substitution: on an index-hot
1,537-ref CARv2, exact header allocation went 12,512→224 bytes,
trailer 24,800→224 bytes. This result does not include avoiding eager
trailer reconstruction and is not signed-path or whole-object timing.
Do not stack independently regenerated producer stamps.
