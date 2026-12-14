# MA2959 · Avoid materializing temporary record arrays during regroup validation

The initial legacy pass only consumes validity and the object digest.
Route that pass through the same parser without retaining the sketch,
base or piece arrays. Keep CRC, length, identity, form, shape, trailing
byte checks and full representation-root validation. Do not change
the persisted data, group boundaries, durability sequence or reports.

Compare retaining-frame and direct bounded modes, each with the
full decoder and the validation-only decoder. Scope the isolated
benchmark to many-piece records first; do not extrapolate to ordinary
stores. Match both visible signed reads and the final grouped tree.
The normal parser's callers still receive owning records.
