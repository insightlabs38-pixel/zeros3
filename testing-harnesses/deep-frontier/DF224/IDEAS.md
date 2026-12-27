# DF224 ideas (beyond the mission)

- Record a lifecycle pass's origin (rule id) in its frames so feed consumers can tell expiry from a client delete.
- Publish tree and volume generations made outside transactions as feed events, so image and volume indexes follow them too.
- A feed over replicated or J2 journals, with one cursor per node and a merge order.
- Removing a non-versioned bucket could drop its history rows, so a recreated bucket starts empty of them.
