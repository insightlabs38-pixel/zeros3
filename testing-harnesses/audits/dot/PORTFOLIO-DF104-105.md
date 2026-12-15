# Current audit portfolio: DF104/105

Read-only integration close `b82b981af56f90bbc8201e3eb055948b738b2ffa`,
engine `379e2843c58b26c3a97af3799f458a923bb302ab`.
[MA3382](ma3382/README.md) independently passed 11 focused, eight
race groups and both Linux cross-builds. Earlier DF103 evidence
is [separate](PORTFOLIO-DF103.md).

| Scope | Status |
|---|---|
| Empty bulk negotiation reply | [MA3385](ma3385/README.md) sealed, current owner; same framing, no new wire behavior |
| Multipart-only replay debt | [MA3392](ma3392/README.md) sealed at real 16 MiB floor; [MA3400](ma3400/README.md) matched stock: ~17.04 MB replay suffix vs 0.24–0.26 MB, exact normal/race |
| Debt accrued while checkpoint busy | [MA3411](ma3411/README.md) sealed standalone; [MA3406](ma3406/README.md) production-floor replay 17.25 MB→0 at one additional generation; [MA3426](ma3426/README.md) populated holdout: 35.32→12.80 MB per warm open |
| Shared journal read tails | [MA3396](ma3396/README.md) sealed tail-only on DF104/105; six ordinary/race, both builds. [MA3389](ma3389/README.md) measures real logical read sizes; gap cutting held |
| Authenticated unit retention | [MA3416](ma3416/README.md) sealed without removing any HMAC/read; [MA3412](ma3412/README.md) isolated allocation, [MA3418](ma3418/README.md) whole warm-open allocs 19% lower by count, 3.8% by bytes; no speed claim |
| Optional shared reopen bundle | [MA3424](ma3424/README.md) combines tail and authentication-preserving scratch with exact signed, runtime race and both Linux builds |
| Private journal-unit roster | [MA3430](ma3430/README.md) first-roster adoption passes exact two-segment, empty/duplicate and signed/race recovery |
| Owner redo preflight | [MA3433](ma3433/README.md) sealed contiguous bounded reads, direct fallback and exact recovery; [MA3429](ma3429/README.md) measured regional call counts |
| Lost redo range allocation | [MA3457](ma3457/README.md) sealed exact single-write buffer reservation; allocation-only, A/A excluded latency |
| Large redo quarantine | [MA3443](ma3443/README.md) sealed streaming fallback with an actual process-cut witness; [MA3451](ma3451/README.md) qualified large-sparse alternative, not additive or a default recommendation |
| Portable owner recovery bundle | [MA3462](ma3462/README.md) combines preflight, bounded quarantine and redo reserve; all actual new process cuts normal/race; sparse alternative excluded |
| Canonical graph identity comparison | [MA3417](ma3417/README.md) exact native/race isolated proof; [MA3421](ma3421/README.md) sealed with runtime race and both Linux builds |
| Low-budget optimizer candidate ranking | [MA3439](ma3439/README.md) sealed exact ordered shortlist; [MA3434](ma3434/README.md) real held-out ranking only |
| Optimizer rank plus score buffer | [MA3449](ma3449/README.md) sealed allocation-forward alternative to MA3439; real curl/CMake controls documented |
| Combined exact rank with posting reuse | [MA3454](ma3454/README.md) sealed alternative to MA3439/MA3449; unchanged candidate and full-sort oracle |
| Active segment duplicate confirmation | [MA3428](ma3428/README.md) sealed exact full-digest shortlist; [MA3422](ma3422/README.md) 19–30% lower warm scan allocation |
| Import component buffer ownership | [MA3398](ma3398/README.md) sealed; [MA3384](ma3384/README.md) measured 5.24 MB fewer staging allocations, signed/fault/cut checks and both builds |
| Binary descriptor validation | [MA3390](ma3390/QUALIFICATION.md) sealed; 4,096-row encoder 8,193→1 allocations, exact signed byte/validation controls |
| Already-verified bulk fetch frame | [MA3431](ma3431/README.md) sealed full-cap byte parity and both builds; [MA3427](ma3427/README.md) separate allocation factorial |
| Optional end-to-end negotiation bundle | [MA3413](ma3413/README.md) sealed client/server together; exact signed bytes, retry/accounting and both Linux builds. Alternative to standalone patches. |
| Multipart reachability roster | [MA3391](ma3391/PLAN.md) blanket trial held: dense multi-part CPU regression despite fewer allocations |
| First retained-history append | [MA3393](ma3393/README.md) held: <0.5% whole-reopen allocation savings, timing mixed; [MA3407](ma3407/README.md) matched physical geometry before interpreting CPU |
| Unavailable journal checkpoint guard | [MA3394](ma3394/HOLD.md) standalone held; [MA3415](ma3415/README.md) separately passed the combined gate |
| Optional combined checkpoint patch | [MA3415](ma3415/README.md) sealed on DF104/105: three controls, unchanged existing bound/failure/cuts, both Linux builds. Alternative, not additive. |
| Optional durable follower notification | [MA3419](ma3419/README.md) sealed, all import cuts ordinary/race and both Linux builds; no default speed claim |

## Integration guidance (no default changed)

- Highest-confidence operational case: the quiet checkpoint debt
  reversal with 4,096 live keys ([MA3426](ma3426/README.md)). Take the
  qualified combined checkpoint patch OR its narrower standalones,
  not both.
- Shared/open memory: take the tail/authenticated scratch bundle OR
  the relevant standalones; the three-way roster/scan/scratch speed
  bundle is held on its uniform-layout counterexample
  ([MA3435](ma3435/README.md)).
- Owner redo call reduction ([MA3433](ma3433/README.md)) is separate
  from both shared-open patches and the optional durable-follower
  notification. The latter is a measured slow-flush option, not a
  general p95 recommendation.
- Candidate ranking ([MA3434](ma3434/README.md)) moved no digest
  or candidate. It is not the CBF ranking policy from LR921, and
  has no claimed whole-optimizer or storage gain yet.

[MA3387](ma3387/README.md) attests identical unstamped edits for six
DF103 candidates, not their gate on this owner. No old producer
identity, failure or performance result is implicitly transferred.

## New scope: signed transfer, price computation, namespace listing

| Scope | Integration guidance |
|---|---|
| Signed bulk scratch | [MA3463](ma3463/README.md) sealed; [MA3469](ma3469/raw/summary.log) independently passed actual configured 64 MiB boundary out of short mode (ordinary/race). |
| Native signed transport | [MA3465](ma3465/README.md) wire scratch and [MA3475](ma3475/README.md) verified decoded scratch are sealed standalones. [MA3486](ma3486/README.md) seals their exact composition under 16 simultaneous signed peers; choose the composition or the standalones, not both. [MA3458](ma3458/README.md) sender reuse remains held. |
| Whole optimizer pricing | [MA3476](ma3476/README.md) stock repeat exposes large timing variation; [MA3481](ma3481/README.md) scalar counting cuts allocations on both corpora. [MA3492](ma3492/README.md) compares both routes and [MA3496](ma3496/README.md) seals the clean count-only alternative; do not stack competing trials. |
| LZRC recoding | [MA3472](ma3472/README.md) exact isolated weighted cutoff; [MA3479](ma3479/README.md) native whole apply no supported speed win. [MA3478](ma3478/README.md) matcher exact but too small and variable. Both held. |
| Namespace listing | [MA3484](ma3484/README.md) isolates lock/sort effect. [MA3494](ma3494/README.md) signed holdout improves wide HEAD/PUT fairness without consistent whole-batch gains. [MA3500](ma3500/README.md) supports a conservative 2,048-entry cutoff; clean MA3506 is separate. [LR924](hosted/lr924-bucket-roster-generation.md) rules out same-count snapshot caching without a generation change. |

[MA3502](ma3502/README.md) independently seals direct bucket XML with
bounded response allocation and unchanged lock scope. Use
[MA3498](ma3498/README.md) for the measured allocation factorial,
not as a substitute for the clean durability and XML gate.
[MA3506](ma3506/README.md) seals the wide-only unchanged sort
outside the lock with a 2,048-entry threshold. [MA3508](ma3508/PLAN.md)
compares its combination with the direct XML patch; do not sum their
independent measurements.
[MA3512](ma3512/README.md) seals the exact XML plus guarded lock
composition; [MA3508](ma3508/README.md) has equal-work signed
interaction results. This is an alternative to the two standalones,
not an additional overlay. [MA3510](ma3510/README.md) separately
prices empty bucket deletion under foreign multipart work; the lazy
count trial [MA3516](ma3516/PLAN.md) has no default recommendation.

[MA3524](ma3524/README.md) seals the no-index multipart delete
fairness option at 32,768 active uploads. [MA3520](ma3520/README.md)
holds automatic count construction (cold cost and mutation overhead).

[MA3536](ma3536/README.md) seals an alternative width-16 automatic
multipart-expiry patch. [MA3533](ma3533/README.md) has actual
process cuts, [MA3530](ma3530/README.md) foreground/cancellation
and [MA3540](ma3540/README.md) matched loose chunk reclamation.
Do not infer a universal fast-storage improvement.
[MA3552](ma3552/README.md) qualifies bounded oldest expiry as
a distinct alternative. Keep the one-row probe cheap and the
unselected part pointers cleared. [MA3554](ma3554/PLAN.md)
tests composition; don't stack or sum savings before it qualifies.
