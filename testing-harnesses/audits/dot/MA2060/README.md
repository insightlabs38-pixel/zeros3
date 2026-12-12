# MA2060: reset the Go encoder within a dictionary candidate
Standalone patch against `4074ce8cc838b1dfee37962979978d1adcefa1ea`, exact
engine `ae171a79ea2fda86844788411c33c35a3b87bfde`. If a candidate tries two
programs with one dictionary, keep its level-6 writer and reset to a new
buffer for the second trial. Go's Reset reloads the same dictionary; output
ownership remains independent, candidate order and strict smaller-than
selection unchanged. No writer reuse across dictionaries or requests.

144 exact production-envelope and planner-layout comparisons matched stock;
native primed store lifecycle passed through reclamation, restart, retirement
and replanning. Both targeted race tests and Linux builds passed. Go producer
stamps are regenerated, which re-keys O/P plan-cache entries without changing
the persisted record format. The [MA2056 screen](../MA2056) measured 36–42%
less allocated memory in the optional dictionary encode lanes; no store-wide
speedup is claimed. The portable script stages/verifies the patch exactly.
