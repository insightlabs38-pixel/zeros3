# DF157 ideas beyond the mission

- Rebuild a pack whose index is lost from the locator in memory: a running server knows every record's place, which would let `repair -from` restore lost packs exactly without a set.
- Staggered checks (Oprea and Juels, FAST 2010): sample one slice row of every pack first, whole packs later. It finds clustered damage sooner for the same bytes; it needs a
  store on real disks to be judged.
