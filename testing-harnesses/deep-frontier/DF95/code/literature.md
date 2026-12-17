# DF95 literature notes

## Marinescu and Dechter, AND/OR Branch-and-Bound for Graphical Models (IJCAI 2005)
- Setting: a COP is a sum of cost functions f_i over scopes; the primal graph joins variables that share a scope. A
  pseudo-tree (adjacent variables on one branch) makes an AND/OR search tree whose AND nodes split into independent
  subproblems: size O(n·exp(m)), with m the pseudo-tree depth, against exp(n) for OR search. AOBB searches it depth-first
  in linear space. It prunes with a dynamic lower bound f_h(n) ≤ v(n), built from mini-bucket (MBE(i)) or DAC heuristics,
  against the best solution found below n. The i-bound trades heuristic strength for preprocessing; caching the AND/OR
  *graph* (context-based merging) trades memory for time.
- Mapping to ZeroS3's objective. A node's option is a variable. The objective is a sum of three kinds of term:
  1. A component term, cphys[c]·[some required holder selects an option naming c]. Its scope is every node with an
     option naming c, plus the requirement chain that makes a holder required.
  2. A per-live-node read term, which is a function of the selection of the whole dependency closure.
  3. Metadata and write terms per node, whose value depends on whether the node is required, and so on all of its
     transitive users.

  Feasibility (cycles, MaxDepth, recorded kept depth, outside depth limits) is a hard function over chains. The model is
  still a COP sum, but its scopes are large and dynamic: the closure a read term covers depends on the values of the
  variables in it. The connected partitions `partition()` forms (raw/shape-*.txt: up to 262 nodes, 19 options) are
  exactly the connected components of this primal graph. That is the trivial AND decomposition, and the engine already
  uses it.
- Where it does not transfer:
  - A pseudo-tree needs every scope on one branch. A shared component held by k nodes (up to 64 in jointMoves, and
    231–383 shared components per family) and closure-scoped read terms put whole delta families on one branch. The
    depth m is then close to the partition size, so the AND/OR tree is no smaller than the OR tree.
  - MBE's partitioned buckets need the functions as tables over their scopes. Here they are computed on demand from
    the closure; the read model runs 12 probes and a whole read per evaluation.
  - A lower bound on a read term needs a bound over every option of the closure, and the closure is itself a choice. We
    have no admissible bound that is cheaper than pricing the read.
- Outcome: no AOBB port. The measured question is whether exhaustive or bounded search pays on the partitions that
  exist. raw/gap-*.txt measures the incumbent gap with an iterated local search reference. The production oracle
  (product ≤ 2^10 when reads are priced) already covers the small partitions exactly.

## perf-book (Bakhvalov), chapters 2, 8, 9
- Ch. 2 (noise, A/A, active benchmarking): pin the work, measure the same arm several times and interleave the arms.
  The solver lab replays the solve on the same graph in one process, which isolates it from candidate generation. End
  to end, A/B and A/A runs are fresh processes (raw/ab-*.tsv).
- Ch. 8.2 (cache-friendly structures, appropriate containers): "stay away from pointer-based containers; an associative
  container is not needed when keys are dense small integers". The touch set's keys are component and node indexes,
  so a dense, generation-stamped array replaces two Go maps: mapassign and hashing were 41% of the solve profile.
- Ch. 9.2 (inlining) and 8.2 (binary search locality): `slices.BinarySearchFunc` with a closure compiles to an indirect
  call per probe in the hot recursion. Writing the same lower-bound loop out inline (identical probe sequence, so
  identical results even on unsorted input) removed most of the 43% the two searches took.
- Ch. 8.6 (prefetching) and the Eytzinger layout suggested in 8.2 were considered for the COPY tables. A per-option
  ends array would add 8 bytes per COPY (+25% of the table) and does not pay once the search is inlined (rgFirstCopy
  is 13% of the remaining solve).
