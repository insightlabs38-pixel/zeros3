# MA166 next: qualify exact owned loose read integration

Compare the LR103 borrowed no-stat path, stat guard, packed-only incumbent,
and small/single-part controls. Keep one-byte lookahead and use ordinary
ReadFile on sizing discrepancies. Protect missing/short files, committed
cursor and no publish on missing source. Verify exact output on signed
multipart completion/replay plus real mixed source and concurrent pressure.
Consider a narrow signed endpoint optimization only if evidence supports it.
