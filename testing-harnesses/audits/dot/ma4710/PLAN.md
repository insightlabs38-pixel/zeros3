# MA4710: shape-aware completion storage with explicit headroom

Test-only follow-up to the native shared-version/shared-error reversal.
The wide reply is still marshaled once for the initial response. Retain
those bytes only when their capacity plus one page fits the exclusively
owned outcome array alone; do not count version strings or error
buffers as savings. Choosing typed storage must not remarshal the
initial response. Require signed normal replies to remain exact and
an independent sparse/shared-error/shared-ID replay type control.
No changes to restart semantics, expiry, or routing; no assumption
about the prevalence of sparse replies in deployment.
