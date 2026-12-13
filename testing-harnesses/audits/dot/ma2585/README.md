# MA2585: qualify releasing completed directory-window scan plans

DF86's future windows are pipelined, but jobs are global and
their completed descriptors remain referenced until the whole
directory returns. Once the serial consumer has finished a
window, preserve its reporting identity and exact stats only.
Clear the descriptor lists/offset map and scan stat, without
touching the signed path, fallback schedule, or delivered
digest map handed to the next active window.

Compare stock and candidate using native signed transfer across
multiple actual windows. Sample only finished jobs from the
serial consumer after each return, never race against scanner
writes to future jobs. Require exact signed results and object
bytes; the measured bound is completed retained descriptors,
not process RSS or the simultaneous active window limit.

The native trace completed 116 files in 10, 4 and 2 windows
at widths 12, 32 and 64. By the end, stock still held 663
completed plan entries; the patched pipeline held zero after
each completed window. Per-file reports and actual stored
bytes matched exactly, and the existing ordinary mutation and
fallback controls passed. Active-window arrays and the
directory's reporting roster were not measured as freed.

All three focused groups and both selected race groups passed.
The clean patch removes only completed scan state; the
instrumented test executable's observer and stock toggle are
not part of it. This does not bound one oversized scanned file
or impose a resident-memory cap on the whole directory walk.
