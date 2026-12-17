# DF123/124 maintenance audit ledger shard

Pinned engine owner `f6020da0439d4ae0cfb017bd66b943afba88cefd`; production
engine unchanged by audit publication. This bounded shard extends the
original campaign ledgers without rewriting older records.

- [Findings](FINDINGS.tsv): confirmed effects and experimental status.
- [Patch index](PATCH_INDEX.tsv): exact candidate bytes and missing gates.
- [Coverage](COVERAGE.tsv): reviewed function slices and SHA-256 pins.
- [Literature index](RESEARCH_INDEX.tsv): explicit model/native boundary.
- [Next ideas](IDEAS.md): qualified prerequisites and counterexamples.

Do not infer whole-engine speed from selection counts, provider bytes or
isolated allocator measurements. Only audit/dot is writable here.
