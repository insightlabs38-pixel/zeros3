# MA3135 · Hoist a no-effect repeated chunk lookup out of CDC pricing

Once a component is in an individual CDC option's seen set, the
result of casStat cannot change its write cost. Avoid that lookup on
subsequent pieces only; keep each piece and read span, first sighting,
actual storage classification, and error/length checks for priced
components. Compare actual g.cdcOpt on packed repeated data and a
repeated-data-free archive control, with exact graph and reopened
payload checks. Count storage metadata lookups, not speedup. No format
change, global caching or skip of verified reads.
