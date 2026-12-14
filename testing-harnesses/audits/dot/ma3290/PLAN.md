# MA3290: The hedge already owns the pointer list for one pending page

MA3281 removed the ready-channel relay when one page is pending.
The filtered pointer slice still allocates even in that common
shape. Borrow the first pending pointer directly from the immutable
call's page slice; if a second pending page exists, copy on append
using a capacity-one clamp. Keep all live pages in the original order
and never mutate the caller's backing array. Test after the direct
ready path with single, tucked-single, multi, and non-contiguous
pending sets, exact cache/close cases and no-network denial stats.
