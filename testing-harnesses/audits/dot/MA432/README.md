# MA432: a density gate did not qualify the Gear-run shortcut
After MA431's real-ELF regression, allow the exact constant-run scan only if at least three of five already buffered positions look uniform over independent words 56 B apart. Otherwise call the old scan directly. Short and wider-mask cases always take the old route. Wrong guesses can affect performance only, not the frozen boundary result.

The native cut/hash comparisons and irregular CDC goldens passed. The synthetic sparse scan still improved 5.74 → 2.31 µs, but the real Go executable was 6.27 → 7.90 ms over five runs. An independent scalar reference invoked the density gate 303 times on the executable and 88 on tracked source; none selected the repetitive path. The regression is not evidence of actual run skipping on that fixture. Additional dispatch cost and trial variability remain possible. Do not select or keep tuning this gate against these two files. Both control cohorts, decision counts, exact scanner patch and tests are retained.

Apply on selected MA429 and use the MA431 golden/benchmark commands. For the independent gate count run python3 code/ma432_gate_diagnostic.py MA429_SOURCE GO_TOOL.
