# MA3357: validate the shared-cache timing tradeoff with real programs

Publish actual decoded frames into the shared pool at the first
speculative read hook. Price incumbent, eager selection, and
selection deferred only when no shared cache participates.
Compare every final byte across modes. The hook instruments
the order deterministically, not real scheduling latency.
No shared-policy change should be selected from MA3348's
semantic gate alone. No new file format or default selection
in this probe.
