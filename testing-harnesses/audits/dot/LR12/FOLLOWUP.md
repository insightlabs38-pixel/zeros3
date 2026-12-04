# LR12 follow-up: price why and when, not just best wire bytes

## Stateless reference

The complete ordered wire beats sorted prefix plus positions. Sorting finds short common prefixes among independently pseudorandom full digests, but explicit positions and per-row prefix lengths outweigh those bytes. A 1,024-row model with independent full digests already spends about 32,768 bytes on identities alone before lengths or framing. This is an explanatory cost floor under that model, not a bound across shared context.

At the 1,024 width, the reused Go gzip level-1 writer took about 565–594 µs median to compress an already-marshaled JSON packet. The raw sender encoded the full same packet in 17–18 µs median in the separate timed holdout. Levels 6 and 9 cost more and did not shrink any 1,024-row holdout here. Existing plain JSON may therefore be a weaker byte baseline than a deployed compressed channel, but a stronger simplicity baseline than adding durable context. Gzip results do not define a universal DEFLATE ordering.

## Where a shared roster could fit

For one 1,200-row context the receiver's packed digest/length vector would be 43,200 bytes before allocator, identity, expiry and lookup-directory costs. The sender needs a reverse lookup; the receiver can decode ordinals from a vector. Actual context hit rate and inventory are not measured here. On revisions 0→1→2, charging one compact bootstrap and refreshing a truly retained known context made the two raw-control totals 82.0→46.1, 81.8→50.0 and 82.3→57.2 KB. No speculative extra context acquisition was hidden; availability without an extra round is not assumed outside this model.

Independent namespace sample: select relative tar paths whose first SHA byte has low 3 bits equal to 3; raw data and native chunks otherwise unchanged. Coverage varies (CPython only 641 target rows). Warm sharing remains high within these unrelated codebases' successive releases but vanishes between Go and CPython. If the receiver has only a known roster, exact native CAS decides every row; no presence bit is rescued by digest equality alone.

For a usable warm packet saving S bytes vs raw, a stale optimistic request of X bytes (+ error response) and RTT R costs R+X/B extra at link rate B. Expected break-even warm probability is (R+X/B)/(R+(X+S)/B). The table uses actual useful-but-stale wire sizes (not only largest unrelated packets) and actual status responses. It is a sensitivity analysis, not a latency claim. On a noisy remote path, avoiding the second turn can matter more than saving kilobytes.
