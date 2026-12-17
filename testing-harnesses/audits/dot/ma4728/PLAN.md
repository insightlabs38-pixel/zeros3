# MA4728: verify the clean signed scratch path from actual offloaded packs

Check the MA4724 clean patch and its recorded engine hash first.
Use a managed in-process remote with real packs, signed offload
and exact upload proof. Close/reopen before forking in the same
server, so successful signed publication must read from remote
storage. Confirm signed destination bytes, at least one authenticated
remote read during commit, and verify deep in normal and race.
This is a correctness control, not a WAN or memory performance claim.

The ordinary phase verified actual authenticated remote GETs. The
first race attempt ran out of Go temporary storage before the signed
fork. Preserve the exact ordinary receipt, build and hash the race
test executable as its own phase, then run that executable directly
with a separately verified ext4 fixture directory. This prevents the
Go test wrapper from forcing the fixtures back into compiler tmpfs.
