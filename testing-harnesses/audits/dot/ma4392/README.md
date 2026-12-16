# MA4392: exact ordinal probe on repeated fan-in graphs
Five alternating rounds of 75 isolated folds, allocating the fixture and one
warm scratch before measured replay. Existing callback ordering, duplicates
within fan-in, absent closure and empty observer output stayed exact in native
ordinary and race runs. At 511 vertices, median process CPU 5.99 to 1.52 ms and
measured-loop allocation 5.85 MB to zero. At 8,191 vertices: 143.79 to 37.12 ms
and 98.10 MB to zero; four vertices both allocate zero. Unlike MA4388, the large
control stays on the bitmap arm. Standalone candidate not selected yet: no
roster-construction or retained memory costs in these samples, and model fan-in
is much larger than the current authority formats often contain.
