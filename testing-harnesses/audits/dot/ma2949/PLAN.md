# MA2949 · Bound the transient read buffer during legacy migration

MA2948 lowered temporary ext4 file blocks but retains full upfront
validation and owns the encoded grouped frames. Separately try a
one-per-regroup borrowed buffer for reading individual legacy files.
The group frame owns its bytes before the next read. Drop any
unusually large backing allocation instead of pooling it; preserve
read failures, validation, append ordering and retirement.

Compare both real MA2942 body shapes on exact MA2948. Keep group
bytes, signed bodies, authority digests, compact reports and final
physical layout identical. Measure complete native regroup,
not peak heap or an isolated read loop. Do not advance if a gain
only appears in synthetic small-file timing or if either codec lane
regresses beyond the change's memory value.
