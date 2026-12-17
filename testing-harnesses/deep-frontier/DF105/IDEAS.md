# DF105 ideas

- **Authority migrate/repair components as segment records.** Imports now write small closure components through
  segments. `authWritePieces` (migrate, peer repair) still writes loose CAS files: 3 barriers per batch plus shard
  directories and later DF101 packing. Routing it through the same sink failed five recovery fixtures that assume loose
  components (AuthorityCrashMatrix migrate cas-before-rename / cas-after-stage-sync "never reached",
  CorruptComponentFailsClosedNeverWrongBytes, PeerAssistedComponentRepair, RecoverPeerClosure). Those fixtures are DF104's
  recovery domain. The change needs their fault points re-derived for segment commits, not relaxed.
- **One root group per import batch.** An imported item still costs about 3 barriers: component segment commit,
  authority record group, and unit. Its root commits run in serial slots, one item at a time. A batch of N
  independent items could commit as one N-member root group, and component writes could share one segment flush.
  That would leave about 1 barrier per batch plus record groups. Per-item preconditions and outcomes would then be
  decided inside one group: a precondition that fails must leave the others committed and keep "unchanged" answers
  exact. This needs its own kill matrix (`TestDF105KillDuringImports` is the template).
- **Segment roll off the leader.** When a group rolls the segment, `newSegment` adds 2 barriers inline in the commit
  leader, while the seal is already in the background. Pre-creating the next segment would remove that from one group
  in every `segmentMaxBytes`. It costs an extra file and a recovery rule for a pre-created, empty segment.
