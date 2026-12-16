# MA4190: clean Parquet 8-byte trailer isolation

On pristine DF110/111 aad58753eed8bee18da5e77d9fccb7a55d18a853,
apply the candidate alone, not on top of an unrelated producer stamp.
Only a true footer whose body would remain larger than the current
inline limit is split. External metadata body remains a single existing
frame, the last 8 bytes use the existing inline frame. No decoder or
wire changes. Boundary-near/footer and gap controls prevent accidental
inline growth in otherwise unrelated pages.

Two actual wide native DuckDB fixtures, all eight exact signed ranges
each and whole signed verification; original typed pages and exact
footprint unchanged. Six deterministic external/inline boundary cases,
3 ordinary / 2 race groups, Linux amd64 and arm64 binaries, exact
forward and reverse. [MA4176](../ma4176/RESULTS.md) shows the independently
measured cold trailer input change. This patch does not carry external
footers, greedy prefetch, cache defaults or a release speed claim.
