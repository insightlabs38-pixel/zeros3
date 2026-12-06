# Follow-up

- Do not widen scratch from 24 to the maximum 1,480 from FSharp. Only 327 of 272,147 admitted signatures exceed 24, and spills preserve exact shape. In the sample, 141 of the spills are in three FSharp binaries, not representative of all CLR.
- The validator knows final counts and can carry them across phases without caching per-blob slices. If this subsystem is revisited, measure range-level locality and charged heap lifetime before retaining all coordinates; do not remove strict admission from the fast path.
- The direct primitive parser and sticky conflict sentinel remain independent alternatives. Keep native content and planner decisions unchanged until a new result supports promotion.
- The next literature work should study compressed metadata shape and access economics rather than treating the reduced #Blob parser churn as a persistent storage win.
