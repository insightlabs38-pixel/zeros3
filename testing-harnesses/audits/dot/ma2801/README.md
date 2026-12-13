# MA2801: exact-owner window-size boundary

Change only the opt-in request window constant from 128 to 16 KiB.
Compare exact stock with windows enabled, its byte-identical
placebo, the candidate, and exact stock with windows disabled.
All 50,112 signed whole/range requests were byte-exact on tiny
and wide layouts plus a normal three-version archive history.
Both shared-cache budgets checked; physical inputs unchanged.

- Tiny: 16 KiB used 0.711–0.865× CPU and 0.732–0.851× wall
  across all six conditions versus 128 KiB. Window-off allocated
  least but was slower in nearly every cache-off paired comparison
  except one paired wall outcome.
- Large pieces: global 16 KiB lowered uncached allocations
  about 17–18%. A default-cache wide warm phase failed the timing
  gate (1.411× CPU, six losses); 128 KiB A/A drift was large too.
  The series does not establish a general global-size change.
- Natural histories: window-off matched or beat 16 KiB on most
  timing medians and allocated less. No reason to activate windows
  by default. Favor another test that limits the new quantum to
  small raw local records and preserves other window sizes.

Keep current default and retain the diagnostic comparison.
