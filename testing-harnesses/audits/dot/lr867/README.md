# LR867 · A range frontier is sensitive to link sharing

Read the request surrogate and bounded-parallelism planner in [WaRP, October 2026 preprint, §§3–4](https://arxiv.org/html/2610.29689v1), the grouped read interface in [AITurbo, FAST 2026](https://www.usenix.org/system/files/fast26-hao.pdf), and the workload/deadline contracts in [Declarative IO, OSDI 2026](https://www.usenix.org/system/files/osdi26-athlur.pdf). These motivate exposing the complete range set and separating fixed request cost, data transfer, and concurrency. The vector and checkpoint results are not evidence about ZeroS3's scrub.

We exhaustively enumerate contiguous partitions of at most 12 ranges, holding each marked requirement, object boundary, cap and gap guard fixed. The candidate chooses once using the stationary independent-worker model. Compare with the better estimated choice between plain and fixed greedy. Then evaluate both under independent pipes or one shared rate and under fixed delay or a delay change after request two. The simulator has no disk, codec or reordering costs. The retrospective floor is not a deployable policy.

Among 432 modeled comparisons per stable family/service, the candidate beat the estimated baseline by median 0.85% (dense) and 5.23% (uneven) with independent pipes. With shared bandwidth the medians were effectively flat; the uneven lane lost over 1% in 32 of 432 cases. Real service was not measured. Sharp shifts also break the single-sample stationary assumption. Hold new planner complexity; MA3170 supplies actual signed layout offsets to the same bounded replay, and MA3168 exercises the simpler gate natively. No proof or defaults changed.

The [MA3170 native trace](../ma3170/README.md) provides 12 actual dense
member offsets (six in the sparse selection). In the [signed-layout replay](raw/signed.json)
the richer planner had no stable independent-pipe win over the
same-estimate plain/greedy baseline in 27 cases, and effectively zero
median difference under sharing. The sparse trace cannot legally merge,
so it ties every control. Keep the richer scheduler out.
