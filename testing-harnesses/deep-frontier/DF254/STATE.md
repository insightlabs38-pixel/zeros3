# DF254 state

- Status: **DF254_READY**. Contributor slot 3 of DF252-DF255; DF255 integrates, qualifies and publishes. Not the final qualifier. Report: README.md.
- Owner token: df254-db8b2112feec. Lease claimed 2027-01-01T12:02:56Z, RELEASED 2027-01-01T15:42:43Z; no renewal follows.
- Baseline pin: research/next 7498f738db0ae013e84d3e32864b54b44660912d (DF248_COMPLETE DF249_COMPLETE DF250_COMPLETE DF251_COMPLETE
  DF248_DF249_DF250_DF251_INTEGRATED, all leases released), engine blob c6317f4a.
  Gates there (DF251 raw/gate.txt): fast PASS 274 s, authority PASS 1346 s, each on its first run.
- Predecessor slot DF250: DF250_READY fff00a10, released, integrated in the pin. No recovery needed.

## Candidate
- zeros3.go blob a4a6ff24890d4caa0cfe827e072f39be6fd0d90b (sha256 e5764bdbc8c9e53765cf83c95807caf32078a0c51808da615402af7fef321021), zeros3_df254_test.go blob ca916502c6d41e803ea3d7d0382ba8ccb5094dbd,
  labs zeros3_df254_lab_test.go and zeros3_df254_parts_lab_test.go (tag df254lab). zeros3_df249_test.go: two lines ask `df254Wants` instead of `due`, which is gone; their assertions stay.
- Evidence: raw/tests.txt (seconds of the new tests for the registry), raw/defects.txt, raw/parts.txt, raw/build.txt, raw/churn.txt. Nothing is pending in this assignment.
- Not run, by assignment: scripts/validate.sh in any form. Producer sums and the source map's lines are not regenerated; the map's row is in srcmap.py.

## Interfaces (section 16zz16; formats and policy are its head comment)
- `AnnRefreshOptions.Steps`: a build in parts stops after so many generations with `errAnnPaused` and `AnnResult.Stage`; the next refresh goes on. 0 ends it. `AnnAbandon(id)` gives it up.
  `VectorIndexAdvance(ctx, id, gen, rebuild, steps)`, `VectorIndexBuild.Steps`, `VectorIndexStatus.Building`; operations `steps=`, `abandon=1`. A load that follows indexes (`vectorRefresh` with 0) ends a build that was begun.
- `AnnResult`: `Repaired`, `Packed`, `Resumed`, `Stage`. Index keys 00 'b' (manifest), 00 'm' (upkeep), 07.. (staged). Count 07.. apart where the size of an index is a price: `KeyBytes+ValueBytes` has it.
- `annGraph.wants` replaces `AnnState.due`. `annBase` is the generation that a refresh goes on from; `annKeepUp` refreshes, `annStep` is for transactions.

## At the merge
- **code/merge.py** answers the 15 places of zeros3.go that conflict with DF255 at 81d547adc (with DF252 and DF253 in it): `merge.py THEIRS OUT`. Srcmap rows: keep all. What is not textual: an index of cells goes
  past repair, packing and parts (`cellsDue`, `cellChange`); `annKeep` evicts by `cmp.Or(g.room, annCacheBytes)`; pages that `join` changed are in `annGraph.mine`, where eviction does not see them.
- The merged tree, tried here in the normal mode: TestDF249Ann*, TestDF251{Course,QueryModel,LoadModel,Beside}, TestDF252*, TestDF253*, TestDF254*, TestDF255* pass, but for TestDF255Prices,
  which fails the same on 81d547adc alone (zeros3_df255_test.go:969: "walk", want "codes"). Retire-all and race were not run on it.
- **The tail before the walk**: fixed in `AnnReader.Candidates`. 16zz12 (`nearWalk.find`) still measures `Entries()`, which has the tail, before its first round; near rows there can fill the list.
  It asks wider until the answer stays, which hides most of it; not measured here.
