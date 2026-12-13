# Pack writer and segment seal audit

Read-only base engine: `fdb3c553890488ad1c9da2f38c94a96513e60944`.
Audit artifacts only; no pack format or persisted byte changes.

[Caller scope](PACK-THRESHOLD-SCOPE.md) distinguishes dense audit fixtures
from ordinary CDC PUTs, which cannot enter the 8,192-row writer guard.

## Ordinary pack construction

- [MA2806](ma2806/README.md): isolate the index + footer stage;
  120 exact complete packs in V1/V2. 65,536 rows saved 3.35 MB
  allocated and 27–31% CPU in that isolated finish stage.
- [MA2808](ma2808/README.md): exact owner/placebo + limited
  threshold of 8,192. 108 complete packs and 1,296 exact signed
  reads. Full dense construction saved 36.5% allocation and
  17–26% CPU. Publication-only timings did not establish a speedup.
- [MA2810](ma2810/README.md) is the standalone source-stamped producer patch and native
  replay. Apply it independently; its source stamp identifies this
  exact base and no other optional patch combination.

## Active segment sealing

- [MA2811](ma2811/README.md): reserve 64 bytes of footer capacity
  in the existing index allocation, preserving single write/sync.
  At 65,536 rows this saved 4.26 MB (44%) with exact sealed bytes.
- [MA2814](ma2814/README.md) is the standalone confirmed patch.
  Exact V1/V2 sealed bytes, focused race checks, five recovery cut
  points, and both Linux builds passed.
- The segmented write variant saved more memory but changed write
  granularity. Its diagnostic is archived, not selected; it must
  separately qualify partial-tail recovery before broad use.

## Composed candidate

[MA2818](ma2818/README.md) qualifies the combined standalone patch.
Do not stack the separately generated stamps. Exact pack files,
60 signed responses, race checks and both Linux builds passed. No
additive timing claim.

## Locator scratch not bundled

[MA2809](ma2809/README.md) and [MA2812](ma2812/README.md)
found repeatable fewer allocations but inconsistent publication
timing, including one fresh-input loss that did not reproduce.
Use a larger exact workload before choosing either scratch design.

[MA2815](ma2815/README.md) completed the larger 65,536-row matrix on the
original locator files. Scoped scratch saves ~0.83 MB at 30% hits and
~3.02 MB at full hits, but is retained only as a bulk memory candidate.
