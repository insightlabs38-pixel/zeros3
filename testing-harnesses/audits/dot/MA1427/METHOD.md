# MA1427: characterize fallback re-sampling under the existing per-pass budget

A fallback invalidator that drops every partial sample on every full mark is correct about freshness but may repeatedly spend the same 4 MiB payload sampling budget on the first packs. Use 48 real, verified immutable raw packs with a fixed partly live mark, no changed filesystem or objects between trials. Compare stock persistent samples, clearing all partial samples at a fixed order, and clearing with deterministic rotating enumeration. Count cumulative distinct packs reached and actual sampled bytes for four calls; do not call rotating a selected policy merely because it restores coverage.

This exercises the real selection/sampling helper rather than a modeled budget. It is deliberately an unfavorable control for blanket invalidation in a nonincremental mark. No product code, reachability rules, or proof behavior changes.
