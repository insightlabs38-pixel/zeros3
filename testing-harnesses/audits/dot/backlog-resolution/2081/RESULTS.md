# Exact standard native bundle fanout reference

Actual Delta and Hudi COW/MOR histories produced with external engines and imported into exact DF215. A common once-encoded union produces byte-identical ordinary native per-base file-tree bundles, each restored independently with exact target roots and deep verification. No format or receiver change.

|Workload|Separate/union chunks|Separate/union logical bytes|Separate/union encoded bytes|Median CPU ms separate/union|Allocation MB separate/union|Total identical output bytes|
|---|---:|---:|---:|---:|---:|---:|
|Delta|22/7|258600/73973|197735/54926|39.749/9.864|13.543/3.981|200129|
|Hudi COW|95/49|1483270/840888|207430/113607|25.770/11.019|8.188/3.202|212444|
|Hudi MOR|104/47|1396109/716971|205952/100476|35.066/9.664|10.692/3.244|211856|

Reference holds descriptors whereas stock opens root readers; CPU comparison is therefore scoped, encoded work and exact output are stronger evidence. No wire savings or network throughput claim. Native 2084 tests a streaming k-way cursor exporter and offline staged per-base directory operation.
