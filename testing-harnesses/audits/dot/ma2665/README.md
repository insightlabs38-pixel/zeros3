# MA2665: avoid remote config probes during unrelated local reads

A remote body in another store activates the process-global read-ahead
guard. The baseline then looks for this local store's REMOTE.json while
sizing read-ahead or checking a settlement barrier. A known remote client
has an observed link profile; a client opened just to ask for the window
would have no samples and give the default anyway. Consult the installed
client in tuning/settlement; keep real remote opens in the I/O paths.

On an actual signed curl archive replay with a second offloaded store:
each stock repeat attempted 66 local config reads during 96 exact range
responses and two more in local deep Verify. Each trial repeated the
same reads and Verify with zero config probes. The existing remote-store
deep-Verify, warm restart, and whole-plan parity focused/race groups passed.

This is a scoped syscall reduction, **not a selected latency patch**:
96-request loopback elapsed medians were 22.6 ms stock and 26.8 ms trial.
Do not infer a throughput improvement. Cold filesystem contention,
multiple active roots, and first-config-open behavior are follow-up lanes.

Base MA2658 `344741835c6bc6940fc14c92275758a88a195155`. The portable
patch is free of the test-only counter. In the launcher, the same
read-config counter is injected into both arms. See `raw/engine.blob`
for the clean candidate; keep it separate from the selected bundle.
