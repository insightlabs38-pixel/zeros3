# MA2874 — Borrow buffered locator metadata synchronously

MA2872 bounded run-open allocation, but still copies each streaming
piece from its buffered reader into scratch. Compare a synchronous
Peek/decode/Discard arm against stock, exact descriptor reserve, and
the copied streaming variant, on the same natural million-record
and small native run geometries. No slice obtained from Peek can
survive a later reader operation. Keep sequential CRC32C and return
the same prefix EOF classification as the one-shot ReadFull path.
