# MA2632: measure the cost of unresolved absent creates

This intentionally conservative experiment does not issue a
per-file creation after loss of an ambiguous native batch reply.
If a new description matches exactly, settle it without adding
a version; if absent, report unknown; if occupied by a different
object, report conflict; preserve existing generation recovery.

Check MA2630's two real delete histories, a normal signed
batch, an acknowledged-by-description commit, a conflicting
writer, and an actually undelivered request. The latter is a
deliberate loss of best-effort recovery; the client cannot tell
a server that never saw it from one that committed and then
lost the response before an intervening delete. This is a policy
experiment, not an unconditional integration recommendation.
It introduces no journal or wire format change.

Ten focused checks across two repetitions and five race
checks passed; the two applicable owner reply-loss controls
passed twice independently. With retained or pruned history:
the delete remained visible as absence, one sibling succeeded,
the target reported unresolved, and no point POST was sent.
When the native batch never arrived, both new objects were
also unresolved (zero writes); this purposely does not satisfy
the old automatic recovery assertion in that owner subcase.
