# F57 ideas beyond this audit's scope

- **Archive cartridges as a cold-domain role.** A cold or offline medium is best used for a self-describing DF158 archive
  written on a schedule that matches the medium's minimum duration (a cartridge per period, bases for increments), not for
  per-pack columns. It needs a retention schedule for cartridges and a status line that says which roots the newest cartridge
  restores; measured sizes here are 1.05-1.45x pack bytes per copy. Needs real offline media to judge mounting and restore delay.
- **Deferred columns for media that are mounted on demand.** Sets now need every domain present at each sync. A domain that is
  allowed to be absent would let new packs stay below their full promise until it returns; the store would have to state that
  reduced promise per pack. Only worth building with a real removable medium and an operator who accepts the window.
- **Provider integrity attestations instead of re-reads.** A cold object store can report a stored checksum without a
  retrieval; whether that is a sound substitute for reading a column (it proves the provider's copy, not the path back) needs a
  real provider account, which this audit did not use.
- **Independent infrastructure.** Every result here used directories on one disk. A spun-down drive, a tape library or a
  delayed cloud class would give real first-byte delays, spin-up counts and restore queues; provisioning them is the operator's
  decision.
