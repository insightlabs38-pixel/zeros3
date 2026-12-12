# MA1957: Qualify combined B7 workspace and posting changes

This zero-fuzz patch combines MA1950 (direct posting arrays and
cursor restore) with MA1951 (single-part and streaming scratch).
Use it instead of stacking independent source stamp changes.
Every original producer sum stays the same. No ranking, sampling
rule, wire format, dependency policy or cache-key rewrite is included.

Eleven focused tests and ten race tests passed, including the
multi-base optimizer apply/reclaim/reopen, direct posting oracle,
short reads, deterministic discovery and exact union programs.
Linux amd64 and arm64 builds passed; arm64 was cross-compiled.
Independent phase benefits are in [MA1947](../MA1947/) and
[MA1948](../MA1948/); do not add phase speedups.
