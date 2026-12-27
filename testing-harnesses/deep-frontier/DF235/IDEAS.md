# DF235 ideas (beyond the mission)

- A plan taken at one instant: under the commit lock with the roots' listings (as a capture is), so a serving store's plan names one
  state, not a state per root. Today it is exact per root and taken after the copies.
- Plans in the domains: each metadata generation could publish its own plan beside its root, so a domain restore is checked
  against the moment it claims without an operator's file.
- Budgets (a file of `serve`) and replica/pool membership described in a plan as declarations, so a recovered server can be told
  which of them to take up; they are of a server, and are left out now.
- A plan's check over a partial copy (one bucket, one owner) as a first-class mode; the DF230 qualification filters it by hand.
