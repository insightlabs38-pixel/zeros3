# DF230 ideas (beyond the mission)

- **Holds for lagging followers.** A source could keep, under a lease per follower (DF226's holds), the versions a follower has not applied yet, so a
  prune or a lifecycle pass does not force its resync. Cost: retention the source pays for a reader it does not control; needs a bound.
- **Resync by catalog nodes.** A resync sends the whole scope history; DF182's scope catalogs share nodes between snapshots, so a resync could send
  only the nodes that changed. Worth it where buckets are large and resyncs frequent (busy pruning, long outages).
- **A follower loop inside `serve`.** `serve -follow BUCKET@SOURCE` with the source's credentials from the environment would restart with the server;
  the client loop here is the same code.
- **Promotion with an epoch.** `follow stop` promotes by hand. With DF228's register, the new writer's epoch could fence the old source's writes, and
  the old source could rejoin as a follower of the new one from its own state.
