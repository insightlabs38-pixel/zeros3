The candidate's exact Linux amd64 build passed. Its first CLI attempt
never reached the quiet-merge test: the pristine storage guard correctly
refused fixture PUT with authorized ext4 at 67,194,880 free bytes and its
ordinary 209,574,461-byte floor. Preserve the native executable; retry
only CLI after verified scratch/closed-source and rebuildable cache
recovery creates actual capacity. Never set the production space floor
to zero or change test filesystem.
