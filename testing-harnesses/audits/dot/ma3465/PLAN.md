# MA3465: clean native signed-stream peer scratch
Qualify exact sender and receiver capacities from the already
validated stream plan. The sender includes the largest plan header,
record or terminator plus its existing signature envelope; decompression
and checksum checks are untouched. Require authenticated tiny, mixed,
max-raw, compressed and record-cap header-dominant cases and the
existing refusal, verified-prefix, resume and wire-selection checks.
Standalone on DF104/105; not a signing or format change.
