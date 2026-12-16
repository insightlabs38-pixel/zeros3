# LR1004: budgeted retirement pricing needs exclusive sharing information

MA4166 showed benefits in real stores after all three older objects were
gone. This independent hosted model tests a planning question, not any
ZeroS3 storage or latency claim: pool byte units released only if every
user of an unpinned resource is selected; charge each rewrite and its
temporary staging against an explicit capacity. A non-retiring owner pins
the resource regardless of selection. Reproduce with `node lr1004/oracle.js`.

Two rewrites costing 4/5 byte units unlock shared benefit 13 only together.
Each isolated rewrite loses; a batch earns 4. If the 6+6 staging units
exceed free space, or an external owner still pins the resource, neither
policy should attempt it. [Picard's closure formulation](https://pubsonline.informs.org/doi/10.1287/mnsc.22.11.1268)
explains the unconstrained dependency/benefit selection. A separate
staging constraint makes that reduction insufficient; see the
[2025 precedence-constrained knapsack treatment](https://www.iaarc.org/publications/2025_proceedings_of_the_14th_ccc_zadar_croatia/simplification_and_optimization_of_project_structures_based_on_precedence_constrained_knapsack_problem.html).

4096 deterministic synthetic graphs, exact enumerate up to 10 roots:
individual greedy collected **80–85%** of optimum total in these cohorts.
Considering single resource-owner bundles raised that to **96–99%**, but
missed the exact optimum in 291/1024 ten-root trials. Greedy singletons
declined some genuinely profitable graphs entirely. Groups and weights
are constructed controls; this does not predict prevalence. Immutable
native live-sibling witnesses from MA4192 are still required. Keep any
production retirement-time rewrite off default; account for raw
temporaries, direct verification and physical release boundaries.
