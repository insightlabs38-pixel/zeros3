# Reproduce LR157

Run `python3 code/replay.py > result.csv` and compare byte-for-byte with raw/state-census.csv after verifying SHA256SUMS. The model depends only on Python's standard library. It enumerates choices of up to four event ticks and every five-valued mutation assignment. An observed mixed result is considered coherent only if the same labeled read exists in an exact instantaneous state during that attempt. The frozen study scope is in code/frozen.md; native qualifier for target drift is MA249.
