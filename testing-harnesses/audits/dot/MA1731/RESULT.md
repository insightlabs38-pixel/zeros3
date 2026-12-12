# MA1731 | Qualified reconstruction planner portfolio

Full patch against DF77/78 6f3505b4ce112793e6ea6245bd2485b0f8933416, or exact incremental patch against the tested MA1730 output. Apply one with patch --fuzz=0 -p1. The combined patch is an alternative to stacking three independent producer stamps.

- [MA1714](../MA1714/): reject families before using an insufficient probe budget. [MA1718](../MA1718/): price incumbent windows from precomputed extents. [MA1730](../MA1730/): within an exclusive repack, reuse parsed metadata without altering the ordinary failed-body reload path.
- Six focused tests, five race checks, Linux amd64 and arm64. Includes exact below/at/above budget, equal incumbent estimate, actual relayout/reopen, existing authority range-serving behavior, the unchanged 448-byte amd64 allocation class, and the B5/real release plan controls. Both application paths reproduce exactly; producer checksum table unchanged.
- In the combined code, comparing the record-hint arms alone saved about 10% B5 and 13% release allocation in the complete estimator. These results are not additive and are not repack wall-time savings.
- Deliberately retain existing estimator format arithmetic and layout defaults. LR565 showed that its proxy does not establish a signed sparse-read win. No format, foreground cache, or policy change.
