# MA319: Dirty-price bits avoid refresh work, but add state on every match

**Preview only.** Mark normal length/distance and repeat length groups
when their encoder paths update probabilities. Preserve the existing
refresh cadence and reprice only dirty groups. An independent full-refresh
witness checks all price arrays at each actual epoch.

| Lane | Refresh epochs / distance refreshes | CPU candidate / stock | A/A |
|---|---:|---:|---:|
| Random unprimed | 16 / 5 | 1.023 | 1.067 |
| Runtime unprimed | 17 / 17 | 1.010 | 1.019 |
| Runtime primed | 24 / 10 | .975 | .997 |
| Periodic unprimed | 29 / 2 | .860 | 1.005 |
| Periodic primed | 29 / 2 | .845 | .988 |
| Mixed unprimed | 17 / 17 | 1.107 | 1.030 |
| Tool binary unprimed | 20 / 20 | .989 | 1.008 |

Five matched CPU and wall rotations over 14 byte-identical encode lanes,
including bounded-output results. Tracking is useful in sparse mutation
patterns, but the hot-path modifications are not worth the mixed-input
regression. Test exact probability snapshots taken at scheduled refresh
instead of writing a new flag for each match.
