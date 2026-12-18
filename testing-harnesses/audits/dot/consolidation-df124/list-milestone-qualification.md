# Combined LIST milestone qualification

- Exact source: `e016d7313297eb09229a120ea4c86e9a93a82a76`, tree `d1d802b68f45749890a52ccd840846a3c9ca2ecb`, native blob `29cc8cf35699c785e6064cea8ec57a14580d544b`. Clean checkout, 9,118 verified projected entries, Go 1.27.0 on Linux amd64. Earlier focused cross-build receipts remain separate. Engine and [14-part replay](replay.log) were unchanged by this report.
- Standard fast: **2,142 passed, 292 skipped, no failures or unexpected skips**; all 2,434 tests newly exercised.
- Strict retire-all: **2,400 passed, 282 allowed skips, no failures or unexpected skips**. All 2,682 results fresh; the strict judge passed.
- Strict native authority: **113 passed, 11 allowed skips, one failure**. The runner denied child process tracing in `TestAuthorityPersistenceLossModel` (`PTRACE_TRACEME: Operation not permitted`). The negative test did not reach its persistence assertions. No other native authority failure was recorded. The authority stage as a whole remains **partial**, with exit 1; no test was waived, disabled, or reclassified.

The failure is consistent with the earlier sandbox limitation. Completing strict authority requires rerunning the unchanged persistence-loss test on a Linux runner permitting the child tracing it uses, under the same exact source pin. [Machine-readable receipt summaries](list-milestone-receipts.json) retain stage, identity and digest information.
