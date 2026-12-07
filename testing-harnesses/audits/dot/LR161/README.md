# LR161 complete: a checked digest does not pin a borrowed byte buffer

**Design model, no new read exception.** This isolates what can justify reusing a lower-layer proof in MA260. A CAS receipt covers exactly the digest, raw byte generation and payload delivered. Direct UUID-file reads carry no receipt. A reusable pointer or familiar path does not protect bytes after the scratch owner writes again. Enumerated native-policy abstractions across depths 5, 9 and 14; at depth 14 there were 1,339 reachable states and 10,269 examined transitions.

| Rule at depth 14 | Accepted | Hashes omitted | Incorrectly accepted |
|---|---:|---:|---:|
| Fully hash each observed nonempty state | 657 | 0 | 0 |
| Bound to exact requested digest and byte generation | 657 | 52 | 0 |
| Reason only from CAS source | 1,283 | 1,256 | 626 |
| Match receipt key without generation | 970 | 678 | 313 |
| Match generation without requested key | 705 | 100 | 48 |

These are finite reachability counts, not risk or optimization frequencies. No cryptographic collision or live adversary model. Only an immediately consumed owned CAS result can export the provenance bit in the selected direction. A direct UUID fallback, new requested value, or potentially borrowed handle must re-establish the guarantee; the serving cache's availability contract is not the diagnostic one.
