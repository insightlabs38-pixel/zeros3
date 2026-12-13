# Whole-verification audit handoff

Read-only owner base: `690e79c4d9efcb166cc3f7a03fb5f9cc4a39c1bd`.
The starting sealed verification engine is MA2682 `f49307ea…`.
Patch only the matching blobs; none of this changes an owner branch.

## Qualified combined patch

[MA2717](ma2717/README.md) contains the three exact bookkeeping
additions on a sealed MA2705 base. Source blob `93d57e92…`; 11
focused groups, seven race groups, Linux amd64 and arm64 builds.
Per-stage allocation savings established; whole-command timing and
a separate remote-tier holdout are not implied.


## Exact bookkeeping

- [MA2705](ma2705/README.md) bounds stale next-use heap work. Its
  sealed result is `c0384497…`. Real archive schedules, use counts,
  corruption checks, and peak retained bytes match. Five focused
  and four race checks pass; both Linux binaries build.
- [MA2709](ma2709/README.md) reuses one digest-index array and avoids
  a healthy bitmap. Code-only add-on on MA2705: `18156409…`.
  Grouping/planning allocates one 4 MiB array less at a million
  entries. The smaller timing control is slower; don't call it a
  uniform speedup. Refresh the source stamp when composing it.

- [MA2712](ma2712/README.md) saves one 4-byte-per-reference planner
  array, with exact schedules and scratch contents. Controlled 393,216
  references allocate 1.57 MB less in the shared case. Timing is mixed
  on small controls; this is a planner memory change.

- [MA2713](ma2713/README.md) bounds result bookkeeping when every
  read has one consumer. The 32,768-record fixture allocates about
  1.45 MB less. Four-worker warmed elapsed improves in all five
  pairs; serial timing is mixed. Plans with shared reads use stock.

## Scheduling is separate

- [LR790](lr790/README.md): normal curl/CMake release pairs tie;
  their stock retained peak never reaches 256 KiB.
- [LR791](lr791/README.md): at 64 MiB under real reordered bytes,
  a read-count scorer saves ~8% reads in one pressured case while
  requesting ~5% more indexed stored bytes. No policy change.
- [LR794](lr794/README.md) and [LR796](lr796/README.md) align ordered
  verification streams before applying the incumbent cache policy.
  A controlled two-object rotation needs 1,385 rather than 1,921
  reads, with 181.60 rather than 261.26 MB of indexed stored bytes.
  Other cases primarily reduce planned retained bytes or tie.
  The sparse solver reproduces all tested archive schedules' metrics
  while allocating 0.195 MB rather than 18.06 MB on its isolated
  sparse-input fixture. These figures are not whole-verify speedups.

- [LR798](lr798/README.md) ran the planner plus actual warm hash/read pass:
  all six rotated pairs needed 28% fewer reads and allocated 30% less;
  paired median elapsed was only 3% lower (5/6 wins). The aligned
  control stayed on the incumbent schedule. Initial deep scan and physical
  I/O were not measured in this phase.
- [LR799](lr799/README.md) found the flat-position and compact predecessor
  combination slower on sparse controlled streams, but better on repeated
  digests. Keep the existing sparse solver for real archive trials.
- [LR801](lr801/README.md) found no shareable SHA prefix in the four
  original release tars. Controlled duplicate keys and deliberate
  common prefixes bound potential hashing savings, not observed CPU.
  Read identities and exact full SHA semantics remain required.
- [LR800](lr800/README.md) exercised the per-group gate in a mixed
  window. None of the original release pairs or 200 CMake roots
  qualified. The deliberate rotation still cut reads and stayed exact
  alongside an unchanged neighbor. Do not enable it by default.

## Coordinating readers

- [MA2716](ma2716/README.md) routed wakeups by waiter role. Exact
  results and race checks passed, but the 8-worker unique and
  4-worker shared controls were slower in all five pairs. Keep the
  incumbent broadcaster; do not replace it with a shared single signal.

## Issue reports

- [MA2715](ma2715/README.md) supersedes the MA2711 issue-page experiment.
  Atomic publication prevents two workers from losing same-page
  reports. Healthy tables drop 25.17 MB to 9.5 KB; sparse reports
  across every page also improve. Separate from the first sealed
  verification bundle. [MA2725](ma2725/README.md) qualified the
  composition and both builds, without claiming resolution of the
  inherited serial performance regression.

## Whole-command gate

- [MA2718](ma2718/README.md): 84 identical reports. The four-worker
  unique fixture improved about 9% elapsed, but one-worker CMake
  and unique fixtures were 10% and 19% slower on their paired medians.
  Preserve the code; do not promote the first combined patch unchanged.
  Isolate the planner and parallel-only buffer first.
- [MA2722](ma2722/README.md) confirms remote-tier fault detection
  and disk-cache seeding on the sealed bundle: five focused and
  two race controls. This does not resolve the serial timing gate.
- [MA2727](ma2727/README.md): all 192 four-arm reports matched.
  Planner-only, full, and restored-serial variants each failed
  the performance gate in a different lane. The original serial
  failure did not repeat for the full bundle; attribution remains
  unresolved. Keep the incumbent and test the parallel ring alone.

- [MA2731](ma2731/README.md) isolated the parallel ring: 72 exact
  reports. A new libarchive serial holdout failed the gate even
  though it bypasses the ring. Keep the candidate unselected and use
  identical-executable controls to distinguish timing noise or binary
  layout from a changed algorithm.
  [MA2733](ma2733/README.md) completed the placebo/toggle check.
  Neither libarchive lane executed the ring, and the one
  eligible unique lane's timing changes were within placebo
  variation. Leave the verifier unchanged.
