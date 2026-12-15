# MA3808: independent public CAR replay holdout

Four pinned go-car fixtures passed exact native range and complete
replay in ordinary and race. The three 1,049-ref fixtures are
the same content family in v1, wrapped v2, and indexless v2.
The fourth has three refs and is the independent small control.

In the retained metadata pass, the fence arm changed cumulative
allocation from 1.25 to 1.04 MB (v1), 2.19 to 1.35 MB (wrapped),
and 1.83 to 1.05 MB (indexless), with 68–69 exact ranges in each.
The small control stayed about 328 KB; no material benefit there.
Lazy index alone did not change wrapped cumulative allocation in
this mixed trace, which actually included trailer demand. This is
one deterministic pass per arm; do not treat its timing as a
speed estimate. MA3838 qualifies the lazy-only patch separately.
