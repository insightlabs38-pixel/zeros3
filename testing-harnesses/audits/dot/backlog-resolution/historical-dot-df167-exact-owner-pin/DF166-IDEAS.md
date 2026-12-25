# DF166 ideas (beyond this batch; nothing here was built or measured)

- **A named, weaker backup proof.** An opt-in `backup create` that accepts objects read back in full within N days, and records that age in the backup, would remove most retrieval
  on archive classes. It is another contract (DF119 IDEAS), so it needs the owner's decision first.
- **Release by policy.** `remote inventory` shows what releasing a run of backups frees; a dry-run planner for "keep 7 daily, 4 weekly" could print the ids. Releases stay explicit.
- **Storage classes that need a restore.** Inventory reports classes; an engine-driven restore request before cleaning or recall is not supported.

