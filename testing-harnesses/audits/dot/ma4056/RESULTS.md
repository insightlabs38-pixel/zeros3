# MA4056: corrected real ext4 kind-8 baseline

The old test stopped before measurement: a Go harness temp-dir override
had put the reopened stores on tmpfs. The MA4072 retry creates each
store under explicit ext4, asserts its filesystem after open, and
retains the old refusal as a useful negative control.

All 39 signed responses per representation mode (36 range, three whole)
matched the three original pinned BF16 wrappers on ordinary and race.
The CDC and forced singleton kind-8 stores allocated **1,589,248 B** and
**1,593,344 B** respectively per family after reclaim: a 4 KiB increase,
not a storage win. Regular file length rose 3,016–3,292 B. The small
range batch asked for 49,152 B in each case. The verified codec source
accounted 1,833,193 B Qwen, 1,583,172 B SmolLM2 and 1,979,875 B OLMo
(37.3×, 32.2×, 40.3×). The paired ordinary/race measurements match.

CDC does not go through the model source observer; its zero in that
column is not zero storage reads. These are actual inode allocated blocks
and codec-source bytes, not measured disk transfer or latency. Forced
representation tests wire/read shape, not default eligibility. MA4058
now isolates the existing plane window width on that controlled format.
