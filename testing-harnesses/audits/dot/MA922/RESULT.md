# MA922: simple tiered CAR memo admission remains a tradeoff
Deterministic cache replay (not signed I/O), capacity ranges based on MA912, five body/index request patterns, seven independent seeds, and 2/4/6 MiB hard model budgets. Reconstructions use estimated resident bytes, not actual time or network traffic. Admitting or evicting a memo can be decoupled from parsed-recipe lifetime; every trial retains exact budget invariants.

- Memo-first eviction favors body retention but repeatedly discards hot indexes. In the 2 MiB repeat workload it used 7.2% fewer base rebuild bytes, but 2.335× index rebuild bytes relative to co-resident charging.
- Independent suffix residency retained all repeatedly requested index pages after warm-up in the stationary 2 MiB workload, at 3.4% more base rebuild bytes. On shifting demand it instead increased base rebuild bytes 14.1% at 2 MiB and 117.5% at 4 MiB, while reducing index build bytes.
- Requiring two recent index observations protected body bytes in one-pass sweeps, but did not rescue the changing hot set at 4 MiB. It also has charged metadata overhead; no win is claimed from the unchanged body-only paths.

No new cache default. A weighted policy would need price estimates calibrated from observed body parsing and the new MA909 index build, then independent mixed signed holdouts; prioritize current clean parse and tail work first.
