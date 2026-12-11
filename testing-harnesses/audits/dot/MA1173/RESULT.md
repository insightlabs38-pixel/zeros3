# MA1173: clean bounded serial reuse

Independent zero-fuzz artifact on DF69/70
`08fcb4bc81baa544ca6de6cd497847a66afe47a3`, engine source before patch
Git blob `a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3`. Use as a standalone
patch candidate, not a default outside existing explicit flags.

- Existing positive minimum-benefit screen plus recompress, maintenance
  worker count one, no explicit preset or block coding, hot destinations
  only. A stage with a selected auto-preset does not take the memo. No
  dry-run, cold, parallel or codec-context promotion.
- In one repack retain a bounded 256 KiB accounting budget of previously
  encoded DEFLATE outputs or raw decisions from accepted pack probes.
  Consume only after the ordinary verified source read. Replacement
  verification, selection, published format, and producer keys are unchanged.
- The signed qualification covers official zlib and SQLite archives,
  a rejected incompressible control, and blocked coding. Output pack IDs,
  probe and write counters, dry-run probe count, and signed content match
  across cloned-store arms; 48 exact responses and deep Verify per lane.
  Exact standalone reapply and ownership/cap boundary check pass.
- This gate establishes exactness, not a new speed measurement.
  [MA1171](../MA1171/RESULT.md) is the separate measured evidence, and
  [MA1170](../MA1170/RESULT.md) is reason not to promote parallel reuse.

All seven test groups passed in ordinary and race runs; publisher proof
is byte-identical zero-fuzz reapplication and no producer-key diff.
Portable builds are tracked separately in MA1175.
