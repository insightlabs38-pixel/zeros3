# LR1054: when to batch exact tier masks over shared authority DAGs
- [InftyDedup, FAST 2023](https://www.usenix.org/conference/fast23/presentation/kotlarska)
  separates shared-block tier placement from cost-aware GC; its provider costs
  and aging projections are not ZeroS3 measurement.
- [Motta et al., 2026](https://www.sciencedirect.com/science/article/pii/S0140366426000277)
  models forecasted three-class placement; prediction is orthogonal to
  exact minimum-tier/mask semantics already in DF117.
- [CakeMask, FAST 2027 Spring abstract](https://www.usenix.org/conference/fast27/spring-accepted-papers)
  provides a nearby example of compact immutable masks with separate mutable
  state. Only the abstract was reviewed; no comparison with its measurements.
- Hypothesis: for a validated frozen DAG, coalesce root requests by tier bits,
  propagate once in reverse postorder, and OR into physical chunk groups. For
  sparse roots, a max-ordinal work list can avoid a global roster scan. This
  preserves only final tier masks, not root callback order, issue reporting or
  first-seen effects. Neither replaces authoritative validation.
- Exact model: 262,144 four-vertex graph/root-mask combinations, 27 larger
  cases, three malformed-edge controls. At 65,536 nodes with 4,096 shared
  roots, separate traversals visit 4,933,733 nodes vs 11,348 for either
  batched arm; the heap peaks at 6,827 entries. With 16 isolated leaf roots,
  all arms visit 16, but dense propagation scans 65,536 slots while the
  work list uses 16 entries. Wide-shared graph is intentionally synthetic.
- Do not use by default. A native trial should measure real closure depth,
  alias frequency, scratch retention, and depth and corruption parity
  before replacing any observer. Already-incremental placement is separate.
- Reproduce: python3 lr1054/model.py; sha256sum -c lr1054/SHA256SUMS.
