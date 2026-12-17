# MA4972: cache placement destination paths, not fresh headroom

In the extracted pinned destination block, precomputed readiness/path strings kept the same candidate order, timing-independent counters, changing headroom observations, staged-byte accumulation, and warm/cold preparation timing relative to each first check. The failure control returned the same early error after four ordered observations and two identical preparations. Hot bypass and empty/tiny paths were covered. Normal and race passed.

The mixed 8,192-candidate fixture kept 339, deferred 7,853, and made identical 14,042 stat calls and two preparations. Allocations in the block fell 3.004→0.009 MB in both lanes. The dense three-destination control fell 2.305→0.002 MB. The large speed ratios compare cheap scripted availability callbacks and are not an actual filesystem or whole-placement speedup.

Select a separate clean runtime test (MA4982) on actual pack masks, changing destination headroom and existing placement/error controls. No physical mount accounting, placement policy or floor shortcut adopted. Do not stack the source-tier MA4962 stamp with it.
