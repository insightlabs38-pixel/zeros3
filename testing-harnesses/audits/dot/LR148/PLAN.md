# LR148 frozen decision rule (before viewing policy replays)

Composition MA226, closed DF46. Data: ordered tree trace from 91 actual
paged snapshots (seven deterministic histories, two reserved). Score
two independent retention caches per verified request: parsed metadata
pages and serialized leaf fragments. Keep exactly the observed native
charges in the model, actual 64 slots/2 MiB per cache plus a budget
sweep. Every page still read and verified; do not score I/O savings.

Candidates (no parameter tuning after holdout): stock first-fill;
LRU/FIFO controls; admit then retire only pages unobserved in current
and prior epoch (epoch-2); stronger epoch-3 pin; stable smallest-hash
admission; epoch-2 with a bounded 512-ID ghost gate. The ghost metadata
cost is separately charged 64 B per peak ID (plus implementation
accounting if later ported). The epoch checks operate over existing
verified page visits. For ties use insertion order. Policies cannot
admit a single charge exceeding the budget.

At the actual 64-slot/2-MiB setting, advance only the simplest arm
that improves missed decoded rows or unserved fragment bytes by at
least 10% on one holdout and does not increase either by more than 2%
on the other or more than 1% on the stable training control. This is
only eligibility for native implementation qualification, never a
runtime recommendation. Prioritize simpler policy on ties and record
all failures. If simulated results reject all, check whether the native
cost concentration suggests a separate opportunity instead of tuning
against the held-out histories.
