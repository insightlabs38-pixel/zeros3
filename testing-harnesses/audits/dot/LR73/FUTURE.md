# Follow-up

- Do not repeat template-count extrapolation: 24,899 exact Roslyn hits were not even one winning adaptive record. Dense local grammar and charged prior dictionaries lose to a small native DEFLATE record.
- A future archive layout could use a bounded per-class dictionary of actual variable-width native reference identities rather than arbitrary tiles. First capture byte boundaries and real duplicate handles, then measure two-level local lookup and charged cold costs. The joint CSharp counterfactual is a useful diagnostic; it does not prove this design can recover ~6.7%.
- Preserve newest-only reachability when dropping a history dictionary. A newly canonical dictionary changing the old component key can erase modest per-record savings even if decoder bytes are exact.
- Return to broader engine paths after this stage; a viable sub-0.1% reference variant is not a reason to spend another audit tuning thresholds.
