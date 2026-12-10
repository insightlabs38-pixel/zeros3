# MA1040: target window lifetime and encoder queue budget

Integrated DF65/66 097a411. Native window encoder, packed raw/segmented/coded modes, finite writer backpressure, regular short writes and input-ownership counters. All 36 exact records and all 90 paced/unpaced encoded digests matched; no active input windows leaked.

- Halving channel capacity from two windows per worker to one reduced peak live input windows from 10 to 6 in all six four-worker 1 MiB matrix lanes. Mixed/copy-heavy lanes generally allocated 5–13% less overall; unrelated allocated ~1.5% less.
- Earlier worker release alone was inconsistent. It reduced in-use windows for related input, but unrelated steady state reused the Go pool less (median 10→14 input buffer creations), leaving overall allocation slightly worse.
- Queue-only timing varied with shape, ~0.87–1.09 of control in this process. Some runs moved base page traffic because different workers picked each job; compare native signed archive I/O before selecting a default. Preserve the simple queue edit independently from early release.
