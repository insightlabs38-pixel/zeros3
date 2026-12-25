# DF193 state

- Status: DF193_READY. Contributor slot 2 of group DF192/DF193/DF194/DF195. DF195 integrates, qualifies and publishes.
- Owner token: df193-a55ef1b63d44. Lease RELEASED 2026-12-25T19:22:29Z; renewal stopped.
- Baseline pin: research/next 63e85fbd472762db6e36385b430047ce032161ed (DF188_COMPLETE DF189_COMPLETE DF190_COMPLETE DF191_COMPLETE
  DF188_DF189_DF190_DF191_INTEGRATED, all leases released), engine blob 6979dffec88f1e4946e7871ea151e20dbf449f52.
- Predecessor slot DF189: READY 2a92a7ce, released, merged in the pin. No recovery was needed.
- Scope: code records, a pack record codec for x86-64 and AArch64 machine code, found from the bytes. Reasons and alternatives: README.md.
- Candidate: commit 988aa4fc75f268a3b37288497183278b53c51166; zeros3.go 95a9ae22b045b8a42f952a331686c7f553601290, zeros3_df193_test.go fb0b204497bf79f7756bca7c1e936eb647d3bc87. The commit after it changes only this file.
- Held-out runs used engine 759ea02d (commit d62d9e65). Since then: Huffman tables built by doubling, one function split; stored sizes of four families are the same on cdeca807.
- **Taken: pack codec 17, store feature `packcode`, section 4b7.** (Codec 16 and `packref3` are DF194's.) No command, flag, route or section else.
- Evidence: raw/tests.txt, raw/defects.txt, raw/hold.jsonl, raw/hold-final-engine.jsonl, raw/records-hold.txt, raw/reads.txt, raw/compat.txt, raw/dev.jsonl.
- One neighbour test fails as on the pin: TestDF152ArchivePlan, same seeds. Not run here, by assignment: scripts/validate.sh fast and authority, or any blanket suite.
- For the integrator: commit d62d9e65 added a 5 MB wheel by mistake and b7dc5bbf removed it; a plain merge brings that blob into the history of research/next.
- Remaining obligations: none.
