# Independent backlog evidence recovery

Historical missing-period recovery, December 23–25, 2026. Publication target: `audit/dot` only. This is preservation of discrete studies, independently qualified native patch code, test harnesses, negative research, and source/qualification evidence. It is **not** a cumulative integration or qualification.

## Verified source snapshot

- Prior published audit checkpoint: `a18cee013c54fba707ae98a44b3d3913282e8c8d`.
- Final evidence tree verified before canonical publication: [`f41df34c9325a5878a6e733cb355525f59edd183`](https://github.com/insightlabs38-pixel/zeros3/tree/f41df34c9325a5878a6e733cb355525f59edd183/testing-harnesses/audits/dot/backlog-resolution).
- Evidence directory Git tree: `ac93d14b89979fcd866872e6f534707dbb983b7c`.
- 2,071 study/evidence directories in the full evidence tree.
- 17,161 blobs read by exact immutable subtree identity for the scoped recovery.
- 17,161 distinct staged path/content pairs verified against the published Git tree; zero missing.
- 1,788 inventoried source archive records, including newly qualified studies.
- 831 byte-identical original archives verified by Git blob hash against local downloaded source, recorded SHA-256 and relative path.
- 957 study/evidence representations verified, with the original archives retained separately when a byte-identical original archive was not published.
- No unverified indexed representations or missing expected study directories.

The [publication index](PUBLICATION_INDEX.tsv) records original archive names, SHA-256 digests, verified representation type and actual relative source paths. All 107 older ledger-only snapshots in the missing period were separately materialized and compared line-by-line against the latest private IDEAS/STATE pair: no nonblank research or state line was lost. [Ledger coverage](LEDGER_COVERAGE.tsv) records the original snapshot SHA-256 values and exact line-coverage results. The public canonical ledgers retain that substantive content; private locators are removed. The index deliberately does not publish personal Library locators or private recovery metadata. The [exceptional fixture inventory](historical-large-fixture-references/README.md) records the few external model-derived or larger research fixture inputs kept separately, plus exact existing owner-source and split trace references where applicable. A verified evidence directory is not a claim that every original ZIP wrapper or third-party input has been mirrored.

## Verification procedure

Each publication batch constructed a Git tree against the exact current audit/dot preimage, preserved divergent files at distinct content-addressed variant paths, verified every staged file's Git blob hash in the new tree, verified the parent/tree/owner author and committer, then updated audit/dot without force and re-read the reference. The final recovery re-read immutable per-study tree identities and compared staged content hashes; unchanged subtrees reused an earlier verified actual Git tree read. Existing source hashes and current native qualification receipts are preserved per study. Neither the engine nor other branches were changed by these archival publication batches.

The current independent accepted count is 307, not a backlog-completion count. Individual later studies and held directions remain in the canonical IDEAS and STATE records. The existing cumulative artifacts were left untouched. DF prompt packages and planning material were not included.
