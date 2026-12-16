# MA4100: lazy body demotion, not another whole preflight

MA4074's ordinary tensor arms avoided roughly 70 MB of allocations but
preflight-only lost all four paired timing comparisons. Delay building
output until the first actual off-diagonal conversion instead; that
prefix is normalized once and only if needed, and the suffix uses the
existing forward decisions. Compare whole upper bound, bounded initial
reserve and optional disabled-call elision separately. Exact body
geometry, wire, plan and bytes on the same independent dense/sparse/
no-op and three full planner holdouts. No default selection without
both race validation and a more convincing cost pattern.
