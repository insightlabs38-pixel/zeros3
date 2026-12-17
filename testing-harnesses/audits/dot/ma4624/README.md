# MA4624: single-copy root insertion in backup publication

Backup creation now allocates its successor root list once instead of
cloning and then expanding it. The predecessor remains untouched.
The general successor clone and release behavior are unchanged.
MA4596's independent insertion tests matched sealed bytes and at
32,768 live roots allocated 7.69→3.42 MB, with a flat 64-root control.
That is slice-allocation evidence only, not whole backup time.

The exact owner patch passed ten existing DF119/DF38 ordinary and race
groups, including backup/create and takeover crash cuts, both Linux
builds, one producer stamp and exact forward/inverse check.
