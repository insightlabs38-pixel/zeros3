# Next: MA61 arborescence, oracle and solver policy

Resume from arborescence (DF39 line 92,695) on the newest explicitly closed development pin after reconciling the actual branch refs. Carry forward exact partition ordering while auditing Chu-Liu/Edmonds contractions, dense tie-break behavior and the fallback oracle. Prioritize method-specific correctness and bounded allocations over speculative optimizer policy.

- Verify returned edge identities and root behavior against brute force and diverse generated closures; price repair after selecting initial arborescence separately.
- Keep known MaxEvals advisory behavior scoped. A global hard budget needs a shared counter model across local, oracle, cascade, lift and restart branches, rollback reservations, and an explicit quality floor on tight budgets.
- Isolate native optimized-record proof and compressed-body layout from arithmetic graph controls. Maintain exact scoped/archive outcomes and never edit protected branches.
