# MA3094 · Shadow J2 compact roots using existing codecs

LR849 found that explicit J2 has no publication units and writes a much
larger DELETE journal span than default compact J1. DF94 enables the
compact2 writer only on J1, even though current replay has those codecs.
In a test fixture only, ask the exact grouped writer to use the existing
compact payloads; do not add a format or alter selected defaults.

Compare J2 incumbent against real J2 mixed JSON/compact records, with
actual signed bulk deletes, current object bytes, archived history,
phase-by-phase logical and ext4 file charges and a clean reopen. After
reopening the candidate, let the ordinary J2 writer append another
JSON group and reopen again. If current readers fail the existing
fence or replay, hold. Even a positive result does not settle all
historical-reader compatibility or warrant changing default J2 behavior.
