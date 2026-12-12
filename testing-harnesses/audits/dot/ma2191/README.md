# MA2191: Signed index LRU order holdout

Three access shapes across 24 actual stub indexes with remote pages prewarmed and decoded chunk caching disabled. 5 repetitions, 3 arms, 128 exact signed responses per lane: 5,760 exact responses total, zero network GET bytes in measured arms. Each request took two index touches. Stock MRU / second-nearest / other counts per trial: single 256/0/0; alternating 128/128/0; varied 153/1/102.

MRU-only paired median wall ratios 1.043 / 0.860 / 0.975 (single / alternating / varied); CPU 1.090 / 0.892 / 0.964. Both shortcuts wall 0.978 / 0.934 / 1.031; CPU 1.027 / 0.915 / 1.093. Identical replay and order; endpoint results are mixed and do not justify selecting the two shortcuts. The earlier MA2189 isolates the order-list work and is not an endpoint performance claim.
