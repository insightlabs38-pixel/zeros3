# Beyond DF229

- **Grants bound to the member.** A grant is a bearer secret for an hour. With client certificates between members (or a key each store keeps), the holder
  could check that the member the claims name is the one asking, and a leaked grant would read nothing.
- **Rebalancing when members join.** Placement stays where it was decided; a planner over `reconcile` could move whole lineages from the fullest members to new
  ones, make-before-break, a bounded number of bytes a pass, with fetches doing the copying.
- **Custody with an owner and an age.** A member could drop holds of a pool whose catalog has not been renewed for a long time, after saying so, so that a
  member a pool lost does not keep its holds for ever.
