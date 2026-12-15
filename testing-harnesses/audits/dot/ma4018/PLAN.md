# MA4018: attribute whole-planner tensor allocation

MA4004 preserved all plans but exposed roughly 1 GB of allocated
bytes per four-version synthetic BF16 dry run, far beyond the
isolated entropy-count savings. Profile separate same-fixture
processes: setup-only, serving optimizer, and optimizer with the
existing NoZN7 control. Use two independent replicates, no plan
cache, and exact shape/options/plan counters. Attribute sampled
allocation against setup and report CPU call sites separately.
Flags change candidate selection, so report causal gaps as
diagnostic, not a normalized speedup; only sanitized top tables
are publishable, not binary profiles or temp paths. Target the
dominant work only after the profiles explain it.
