# MA4220: native fully-live raw sampler threshold under proven page states

MA4198 qualifies the 16,384-record guard for correctness. Benchmark
that exact stamped candidate and the incumbent on four native sealed
pack sizes, full and half live, at bounded and unrestricted sampler
budgets. Replay rotated pairs, with actual pre-measurement file-page
snapshots: none resident vs all resident. The packs are temporary and
owned by this test; never drop system caches. Match every selected
byte count, exact estimate bits and returned error. Report normal
timing and allocations separately, with race only for qualification.

[LR1020](../lr1020/README.md) showed that a successful hint could leave
all pages resident when already mapped or on tmpfs. Refuse those
states in the claimed cold cell. Fixture directory stays on ext4;
compiler scratch stays on tmpfs. No device latency, physical-media
coldness or service-level claims. No new engine changes.

The stamped engine embeds its own Go source. Go refuses embedding a
symlink, so the sampler fixture uses a SHA-verified regular copy of the
unchanged MA4198 candidate. Preserve the initial refusal; no timed
trial ran in that attempt.
