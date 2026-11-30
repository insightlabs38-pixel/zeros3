# DF13 methods

## Opportunity and native costing

The initial cohorts use exact native XD generation for each ordered
eligible base and all two-base sets, through the existing same-bucket
graph. Authority proofs and real placement are common to every lane.
The mixed lanes also offer the existing structural, canonical, splice
and compiled candidates. In the mixed oracle the native compiled
generator visits all earlier eligible sources under its usual format
and memory limits. Its direction, supported codecs and capacity
bounds are part of the registered catalog. The engine's bounded
component-assignment oracle is separate from the all-base catalog.
Any remaining model regret beyond its coverage is planner-relative.

The option audit substitutes one candidate into the all-CDC selection.
It prices immutable dependencies and existing shared records in that
state. This is one counterfactual and is separate from complete
physical placement. Positive marginal by itself provides no guarantee
of a smaller global state. Packed receipts include proofs, staging,
authorities, physical packs, retained bases and any active persistent
index. Total materialized bytes come from the graph's decoded-source
cache misses. Nomination exposure sums the sizes of sources referenced
by encoder proposals and can count a source many times.

## Signature and retrieval mechanisms

Winnowing motivates locally stable q-gram selection independently
of content size. This prototype uses DF12's centered local minima,
32-byte q-grams and forced maximum gaps. Under independent continuous
ranks a central minimum occurs with probability 1/(2r+1). Real ranks
overlap and correlate. Long equal-rank intervals force boundaries and
do not inherit Winnowing's match guarantee. A local landmark survives
a move if the full determining neighborhood is unchanged. A contextual
pair also requires the next selected landmark and the exact distance.
Edits between otherwise identical anchors may break the pair. Equal
fingerprints are advisory and all derived objects are verified by
the native encoder and publication path.
[Schleimer, Wilkerson and Aiken](https://theory.stanford.edu/~aiken/publications/papers/sigmod03.pdf)

LSH Ensemble partitions by set size and makes Jaccard-oriented indexing
usable for asymmetric containment. DF13 takes a fixed local density
instead of an object-wide ratio. It avoids the difficulty of converting
a whole-object similarity threshold to the local storage cost. It pays
a linear feature acquisition pass and more metadata for large objects.
The analysis supplies a competing containment architecture rather
than a benchmark claim about its unimplemented LSH variant.
[Zhu et al.](https://arxiv.org/abs/1603.07410)

For each target, a sampled term has nonnegative weight w, either
uniform or based on allocated CDC record price. The economic arm
divides each uniquely held chunk price across its target landmarks.
A chunk still retained by another eligible object receives zero
weight. This estimates locally reclaimable physical value with bases
kept. Future representation changes, placement rounding, read costs,
and the worth of releasing several shared holders together fall
outside the estimator.

Posting lists are sorted by document ID. The query uses shortest
lists first and completes each first-seen candidate's score with
binary membership tests. An unseen candidate can only hold terms from
lists that have not been traversed completely. The sum of those weights
is an upper bound. Stop with a certificate only when the kth full
score exceeds the bound or all positive lists were traversed. A work
stop retains all skipped-list weights and reports approximation.
Strict comparison preserves deterministic tie ordering. This adapts
a threshold argument to fixed weighted binary postings. It does not
inherit middleware instance optimality.
[Fagin, Lotem and Naor](https://arxiv.org/abs/cs/0204046)

For q positive terms, P visited postings, S distinct eligible owners,
and maximum list length N, query work is O(q log q + P + Sq log N),
plus retained top-k ordering. Fewer visited postings can coexist with
many membership probes. The experiment budgets both separately.
Signature extraction is linear in input bytes plus retained marks.
The ephemeral index is proportional to total retained signatures and
postings. Native re-planning rebuilds that index. A disk format,
incremental compaction and stale-query recovery remain separate.
Worst-case adversarial skew can require all postings to certify an
answer. Sublinear work is established only for the registered skew and
rare-term cases, relative to the corresponding linear tests.

A second query can zero terms covered by the first candidate and
search residual postings for a complement outside the first shortlist.
With certified searches this gives the best next choice for those
fixed weights and first base. Coverage on fixed exact sets with
nonnegative static weights is monotone and submodular. The native
storage objective also pays dependent bases, independently visible
records and packing costs. It cannot be assigned the same guarantee.
