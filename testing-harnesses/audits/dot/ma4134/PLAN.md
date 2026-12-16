# MA4134: audit whether predicted compression is actually materialized

Current source prices dry structured candidates with packPriceLen but
publishes through the standard ingest sink. Routine reclaim selects
partly/fully dead packs, not live raw packs unless configured to recode.
Treat this as a hypothesis, not the explanation: run existing checked
repack with explicit recompression and KeepUnchanged after normal reclaim.
Retain an untouched CDC control and independently test PriceCurrentStorage
which predicts the current sink's raw estimate. Compare all three phases,
marked digest categories and native ext4 allocation. Every current signed
and historical verified response must match after the control. No change
to compaction cadence, defaults, production pack bytes, or ownership.

The MA4130 preliminary normal digest trace shows all 17 old switched
chunks retire, but all 18 new live model payload records are raw.
Do not confuse this with retained obsolete data. For each phase,
quote packPriceLen on the real verified component bytes, independently
from observed stored payload lengths. Measure extra repack bytes to
test the cost of realizing the price. The archive, mixed and
PriceCurrentStorage controls remain distinct.
