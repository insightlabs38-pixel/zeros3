# MA1434: prime incremental pack usage before testing a changed mark

MA1425/MA1426 never established a usable previous count in the target transition. MA1433 diagnosed an absent previous usage snapshot despite a graph-delta mark. A full-scan rebuild installs a graph but still returns that full-scan result; the next stationary delta initializes incremental counts. A change before that prime must take the fallback. Add this missing stationary pass and explicitly require a populated count before mutating roots.

Run both controls: real history prune across a warmed graph and a snapshot-leaf transition with duplicate physical copies but unchanged primary-only geometry in the nonprimary pack. Require fresh-equivalent records/selection and no broad invalidation of an unrelated pack. This is an audit-only graph experiment and does not replace MA1430's separately scoped first-prune behavior.
