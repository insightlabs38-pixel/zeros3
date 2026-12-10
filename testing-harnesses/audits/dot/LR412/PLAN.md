# LR412: recent-repeat takeover for the slow phase shift (staged)

Native LR411's segment admission protects mixed traces but lags hot-root shifts. Hosted model on 40 seeds per synthetic workload, using LR410 measured root charges and warm parse weights: two recent observations while the prospective victim has gone unreferenced moved predicted phase-shift capture from 73% to 93% of avoidable parse work and short-burst capture from 48% to 68%. It reduced modeled hot-pair capture slightly (50% to 48%); LRU remains stronger in pure bursts (79% modeled). These are counterfactual modeled parse-work fractions, not CPU measurements.

Test basic segment admission and one recent-repeat override at the same charge cap on native packed roots. Compare mixed, one-pass, alternating, shifted, bursty and exact workloads with duplicated unchanged and detect churn. Any actual serving policy must bound admission metadata independently.
