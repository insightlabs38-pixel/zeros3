# DF126 ideas (beyond the mission, not done)
1. **A retry token for snapshot creation.** A lost reply to `snapshot create` leaves a snapshot the client cannot name, and
   a rerun makes a second one that pins the same history. A client-chosen snapshot id would make the request
   repeatable; it changes the request, so it needs a capability flag. (By reading; not measured.)
2. **Outcomes that survive a restart.** A namespace batch's result lives in memory, so a server restart between a batch and
   its retry ends in "outcome unknown". Writing the token and sequence with the batch's journal group would settle it.
   First measure what those bytes cost per batch.
3. **Remember what ingest already knows.** Ingest tries to compress each chunk, then maintenance samples and probes again.
   One bit per chunk (compresses or not) in the pack index would replace the raw-pack sampling, the loose probe and
   their sampling errors. It needs a format revision, so join it to one that is planned anyway.
