# MA3031 · Apply bounded exact row reduction on the bundle reader

The qualified exporter reduces repeated chunk rows before
sorting; the verifier/import reader still holds every occurrence.
Reuse the same bounded builder only after each incoming or
base manifest passes its existing verification. Keep true
occurrence count/budget, canonical order and contradictory-length
checks. Do not skip reference readability, digest, footer or EOF
checks or change staged publication. Compare whole full and
delta verification on real archives, shared and unique controls,
then rerun import/restore lifecycle under the candidate.
