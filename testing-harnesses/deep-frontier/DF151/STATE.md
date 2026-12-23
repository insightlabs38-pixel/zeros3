# DF151 state

- Status: ACTIVE. Owner token df151-26d199bda6ac. Lease expires 2026-12-23T14:18:47Z (renewed at checkpoints). Integrator slot 4 of DF148-151.
- Baseline pin: research/next 1fc9e1f78ea8fee80fd1e4dcdf62f056dd8012de (DF144_COMPLETE DF145_COMPLETE DF146_COMPLETE DF147_COMPLETE
  DF144_DF145_DF146_DF147_INTEGRATED, all leases released), tested source e520a421, engine blob de6605d6d733d87d1abbf3f839be305e9b36b86d.
- Recovery: none needed. DF147 is published and released.
- Done: own part with tests, docs and held-out results (raw/holdout.md). Sections 15l and 15m of zeros3.go; no stored format changed.
- Own part is substantively ready: raw/tests.txt. Waiting for DF148, DF149, DF150 (all active at 11:18Z, polled every five minutes).
- Integration rehearsed on their work in progress (8fd968ff, 6746fd47, 11ea1a04) in a disposable worktree; code/integration/ holds the
  conflict resolutions (r148, r149, m150 in that order) and what follows them (tree.py, online.py, the two tests). Remove it when merged.
  Found there: DF149's log cleanup ran for file trees in DF150's shared removal; one importer check of DF149 is easy to lose in the merge.
- Next: at their READY verify hashes and leases, merge, extend, audit lost lines, named tests, maps, producer stamp, costs, gates.
