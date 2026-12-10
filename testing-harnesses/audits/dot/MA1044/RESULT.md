# MA1044: uniform fast lane and density-triggered exact suppression

On the bounded MA1038 scanner. All three windows, slot limits, fixture kinds and known/computed-digest table comparisons matched. Tested uniform bytes, all zeros, two almost-uniform patterns, Git TAR, random and unchanged controls.

- Verified-uniform chunks can emit the first p.Slots identical anchor attempts or none if the constant hash is not sampled. At 32 MiB, selected uniform case 272→21 MB allocation and ~298–344→4.2 ms; zero not selected 34–38→3.1 ms, no allocation gain. Correctness is gated by checking every byte in the input chunk, not its sample.
- Density-triggered consecutive suppression reduced almost-uniform allocation 272→36 MB with exact 108/12,017 accepted counts, but ordinary random and real timing was less convincing. Do not enable the gated loop as is; this prototype still performs its armed-threshold comparison inside normal sampled traffic.
- MA1047 isolates the uniform-only shortcut in front of the original loop and considers a per-chunk repetitive hint before entering a separate exact suppression loop. Hints may choose work, never discard verifiable distinct anchors.
- Initial branch-coverage fixture crossed the sampling bit cutover by 257 bytes; prescribed expected cap adjusted and initial log retained. The checked fixture subsequently exercised both branches.
