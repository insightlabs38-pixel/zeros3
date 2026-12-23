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

# Second held-out plan, committed before its inputs are fetched

The first set found a defect: sketches counted a window once per record, so packs of files that repeat themselves were never joined (argocd-manifests alone +30%); a test that
assumes the opposite found another: chunks that do not compress were priced as shared. Both are fixed; the first set counts as development data for the serving path since.
Engine: this commit's zeros3.go. Inputs: code/held2.tsv, same rules. Runs: scenario 1 (server, pin new new pin), then 2 with three releases kept and one, and 3 (archive), in process
on a simulated clock (a pass an hour, a release a day). Nothing in the engine changes after the fetch.
