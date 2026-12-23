# Held-out plan, committed before any of its inputs is fetched

Engine: this commit's zeros3.go. Baseline: the pin 3286e72a (blob 41fabe8c). Nothing in the engine changes after the fetch; if it must, the set becomes development data.
Inputs: code/held.tsv, fetched by DF132's fetch132.py. A family whose pattern matches nothing is dropped and named in the report.

1. **One store for all families, over S3** (DF132's colpanel, online maintenance, server default policy): each step stores a release of every family and deletes the one
   before the last three; three quiet days; every object read back, `verify -deep`. Two runs per arm, interleaved. Mean and final allocated bytes without the plan cache,
   maintenance CPU, cold and warm reads.
2. The same in process (code/zeros3_df152life_test.go): writes, first reads, reads in turn, with one release kept (short retention) and with everything imported at once.
3. **Archive profile** in process, three releases kept: bytes, deltas, first reads, reads in turn.
4. Families alone in a store, in process, serving profile, including the controls (fonts, one release of rxjs) and random bytes.

Expected from development: 1: -7 to -13% bytes, CPU and reads level. 3: bytes a little lower, about half the deltas, faster reads. Controls level.
