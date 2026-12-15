# MA3832: clean single-piece Git replay borrow
MA3804 demonstrated a clear byte-allocation win only from removing
the redundant clone of a single checked compressed piece. Price the
header scratch out of this patch. Keep exact fetch, 64 MiB total
piece bound, write order/error behavior, trailing digest and original
multipart stream concatenation intact.
Confirm compiled exact original bodies on both authentic Git packs and
all eight historical fixtures, common short-write boundary behavior,
and one valid deliberately split zlib stream as a fallback control.
Seal forward/inverse only after normal/race and both Linux builds.
