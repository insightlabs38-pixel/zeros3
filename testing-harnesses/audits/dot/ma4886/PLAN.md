# MA4886: proposed clean native describe envelope, not queued

If MA4884 validates independent concurrent inputs, consider retaining
only the envelope optimization. MA4882's inner adoption alone was mixed
under race; omit it unless the holdout establishes independent value.
Use the original batch budget to guard at 128 KiB without a new count.
No change to auth, views, request parsing, budget rejection or stored
format. Native batch reporting outside describe remains stock.

Only stream trusted typed results of the internal v1 describe call.
All short/default raw bodies must have the same JSON treatment as before.
Use one pristine DF123/124 stamp; do not layer on MA4880. If both producer
changes merit a combined carry, compose from pristine and requalify it.
