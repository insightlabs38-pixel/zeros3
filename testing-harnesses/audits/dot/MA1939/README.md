# MA1939: Qualify private scratch across query posting runs

Reuse private scratch for bounds, probes, body bytes and temporary
per-run IDs. The final ordered result owns independent storage.
Older on-demand directory reads, oversized bucket semantics, retired
IDs, run order, and wire bytes remain unchanged. This does not add
a compact directory, new policy or alternate merge.

[MA1937](../MA1937/) measured 38–58% less cumulative allocation in
three 40-run query traces. This qualification adds 10 focused tests,
9 race tests, and Linux amd64/arm64 builds. Eight concurrent callers
exercise retained and on-demand directories and verify that one
query never changes another's result. Arm64 was cross-compiled.
The exact source stamp, unchanged producer sums and zero-fuzz
reconstruction are in the receipt. This is independently applicable
to the pinned DF79 engine; do not stack independent stamp edits.
