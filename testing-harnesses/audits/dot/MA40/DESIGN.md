# MA40 design, before scoring

DF38 is the newest explicitly closed upstream. Compare atop the verified LR28 core, not the optional frame experiment. Isolate four levers: parser-owned decoded sequences, direct append to the final output, compact FSE inverse, and reuse of validated sequence tables within the parse proof. Compare immutable predefined tables separately from compaction. The already-validated table variant preserves input grammar checks, the full byte comparison, and independent checked replay.

Six LR28 fixtures and two modeling settings must retain exact stream, plaintext, skeleton/units/checkpoint/stat hashes. Measure native parse and replay independently. Hold out another encoder level. Call CPU savings only when paired repeats support them. Keep negatives separately, and measure increased live heap through a raw tail before recommending broad scratch reuse.
Sixth candidate: let a replay frame reuse its decoded explicit/modeled triples after each block is synchronously rebuilt; test independently on whole and ranged replay.
