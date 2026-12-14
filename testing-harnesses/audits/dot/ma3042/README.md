# MA3042 · Same-handle snapshot identity prototype

Taking identity and bytes from the same open file removes one path
stat by inspection; it also means those results describe the same
opened inode even if another process replaces the path. The native
replacement test returned the original from the old open handle,
the replacement from the new one, and exact bytes at five limits.

288 signed session opens and five signed lifecycle groups matched.
Median signed-open wall 0.945×, 6/9 pairs lower, range 0.666–1.190×:
no reliable speed claim. This sandbox denied ptrace; no syscall
counts were measured. MA3049 qualifies a clean DF94 patch.
