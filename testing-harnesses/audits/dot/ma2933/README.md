# MA2933 · Hold Repack source descriptors and offline classification

Compare packed source descriptors and offline manifest-first
classification independently and together. On two real ext4 runs,
49 packs were selected and one replacement was written. All 288 signed
outputs and both physical trees matched. The compression-enabled
lane wrote the same pack bytes because the fixture was incompressible;
it is not codec or cold-carry coverage.

Allocation differences remained below 0.4%. Neither independent
change gave a repeatable whole-command CPU/wall benefit across
both lanes. The combined arm was ~3% slower in raw wall and ~5%
faster in compression-enabled wall; direction did not replicate.
Keep the test and source transform, not a shipping patch. A native
compressed high-manifest-density fixture is needed before reopening
the classification question. Replay with `bash ma2933/run.sh`.
