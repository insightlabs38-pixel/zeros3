# MA1007: qualify exact decoded-window ghost FIFO rollover

Keep only MA1003's exact rolling queue. Until capacity, keep the existing append growth. At capacity overwrite the oldest data slot and advance the head; preserve ghost membership, FIFO order, checked hot-hit path, output, admission, budgets and counters. No one-lock change and no tiny-cache bypass.

Compare against an independent stock shift-append FIFO over more than two aggregate turnovers and verify exact signed replay on stock Go CLI ELF and gofmt PE held out from the short MA1003 signed screen. Test first touch/direct, later cache hits, concurrent warm reads, exact producer identity, DF64 descriptor, exact patch and standalone linux targets.
