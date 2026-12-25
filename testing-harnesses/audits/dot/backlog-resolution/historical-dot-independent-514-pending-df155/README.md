# 514: DF153 target-index amortization, reverse match interval reference
New DF155 independent test-only algorithm. One native target index per candidate family, match each base against it and transpose exact reverse COPY spans into target coordinates. An ordered greedy interval sweep chooses verified nonoverlapping copies and exact literals. This is not equivalent to native forward greedy locality; output bytes must remain exact and actual native framed representation is encoded and independently decoded each pair. Real Go/ELF/DEX versions (4MiB prefixes), 2–4 candidate bases, default/stepped-locality64, three balanced paired repetitions, group build/match/encode CPU, allocation and wire quality, best envelope is not the planner's full objective. No native adoption or format/proof change.


Exact original historical artifact sha256: 6beb1a16736ebc1be9a483d2ebf6d6c9ea78d7f092ae83dff56f8c8e493fac86. Independent study or checkpoint; not a cumulative patch.
