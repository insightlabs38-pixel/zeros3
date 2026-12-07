# Reproduce LR161

Run `python3 code/proof.py > state.csv 2> counterexamples.txt`. Standard library only. Both outputs are deterministic and can be compared byte-for-byte after verifying SHA256SUMS. Model scope and positive/negative controls were frozen before examining counts. MA260 supplies native CAS and UUID-file counterparts, not the same abstract state model.
