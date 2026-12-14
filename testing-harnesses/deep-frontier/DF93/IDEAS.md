# DF93 ideas (future research beyond the completed scope)

- **Root tables for full verify/gc marks.** DF93 lets stats and the reachability query take snapshot roots
  from the DF89 memo once the stored frame and pages re-hash to it; full verify, `gc` and graph builds still
  JSON-decode every descriptor (DF89's contract keeps full readers unchanged). In the DF93 lab that decode was
  45% of a stats scan and 73% of a membership query before the change. Extending it to the fail-closed
  destructive paths needs its own review of GC's issue semantics and a budget policy shared with the graph's
  snapshot roots, which is why it was not folded into an analytical batch.
