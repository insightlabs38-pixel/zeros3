# MA2799: splitting file and mmap scratch did not remove the allocation

Tested a separate mapped read helper without changing the mapped
fault guard, byte copy, CRC, decoded row, position or bound checks.
On 1,024 native archive rows, mapped and file-backed reads matched.
Both mapped implementations still allocated 1,024 times. The
generated helper contains an allocation even though it never
calls `os.File.ReadAt`.

The compiler reproducer then isolated the remaining escape:
a copied 56-byte scratch moves to the heap when sliced into the
standard `crc32.Checksum` call. An equivalent direct table
calculation in the same source keeps the copied scratch on stack.
This is compiler and code-path evidence, not an argument to change
checks or to replace the accelerated CRC without measurement.

4,718,592 paired native batch requests on large and archive
fixtures agreed exactly with point reads and unchanged files.
Timing mixed, with one large mixed CPU gate miss. Keep stock.
Compare checksum-equivalent stack and reusable-scratch options
separately before pursuing any new mapped-row implementation.
