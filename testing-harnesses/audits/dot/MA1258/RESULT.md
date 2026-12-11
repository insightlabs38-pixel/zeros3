# MA1258: inline the first owning root on cold-offload plans

**Outcome: standalone and MA1248 add-on candidates.** Store the first
canonical root directly per pack, promote on a distinct second root,
and retain the incumbent bounded set and sorting/hash on multi-owner
packs. A singleton proof hashes the same root delimiter wire; empty,
1, 2, 3, 64, 65 and 66-owner and ignore controls are exact. Root
observation, sparse metadata selection, group sorting and upload
semantics are otherwise unchanged.

Pinned DF69/70 `08fcb4bc81baa544ca6de6cd497847a66afe47a3`. Both
patches apply with zero fuzz and recreate source
`ca6d2306bc8202ee3100762fa11b92147683caa49dd3cd3eff717a8f7849c329`
with unchanged producer keys. Six focused normal/race groups include
the real 108-pack no-alias and alias-heavy bundled cases, six exact
signed reads per test mode, full readback and deep verify. Linux
amd64 and arm64 no-CGO builds pass. [MA1255](../MA1255/RESULT.md) measured
ordered group equivalence and planning allocation; no upload speed
or broad multi-owner claim.

Apply one patch form. Standalone includes MA1248 and the earlier
MA1191 grouped binary planner; the other patch is only the incremental
owner change for MA1248.
