# MA3320: One cheap padding decision per actual ingest buffer

MA3314's unconditional exact prefix gate helped the warm signed
45 MB padded image but the small real inputs were mixed.
LR901's per-phase guard paid overhead on normal fragmented data.
Instead choose stock or prefix scanning once per existing pipe
buffer, based on two vs four constant-word hits at eight offsets.
Samples select a method but never corroborate a skipped byte.
Both methods must return the same full Gear state and chunks.
Serial ingest is untouched. Check gating incidence, authentic
full images, actual live pipeline selection and identical signed
PUT/GET/ETag and chunk IDs. No new default or policy before evidence.
