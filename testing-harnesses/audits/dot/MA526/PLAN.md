# MA526: adjudicate the dense control before adopting the wide parser

Use the exact verified MA522/base binaries from the first run, no recompilation, and repeat the four representative native inputs with small and 64 KiB controls. Expand to four original runs, four candidate runs and four runs of the identical original binary. Mirror process order so loader and cache drift are not misread as the proposed effect. Pair fixed exact spans/roots/recipes with process CPU and bytes.

Hold if a 64 KiB real file shows >8% excess median CPU over its same-binary alias and a majority of its matched runs agree, or if bytes/geometry differ outside the intended lane. Forward the large short allocation improvements only if the dense concern is resolved; no favorable short percentage overrides a reproduced control regression.
