# Independent group-append buffer patch

Port only the presize+reuse code selected by MA2744, without
diagnostic flags, singleton frame borrowing or group-rewrite changes.
The existing parse loop still defines physical layout. Reuse owned
buffers only after the writer and index-copy operations return.
Require exact group receipts on both native holdouts, existing B9
actual object/GC/online/reader concurrency and fault tests under
race; verify producer stamp and amd64/arm64 builds. This does not
replace the established process-kill crash matrix with these checks.
