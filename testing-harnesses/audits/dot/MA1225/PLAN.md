# MA1225: observe last-two cache locality on signed reads

Stage 80 ordinary raw objects as cold remote packs and warm their
parsed stub indexes. Benchmark stock, tail-only and last-two arms
over three request patterns: same, alternating top two, and rotating.
Measure actual hit positions and row depth, and report requests
consulting decoded index at all. Keep ordinary chunk cache as one
control and disable it only in the explicit range-path lane. Preserve
exact bytes, memory accounting and origin controls; no scale claim
from the synthetic MA1220 kernel alone.

The tiny-object pilot left all reads off the remote index path. The
qualification fixture uses the known DF22-scale objects and requires
real offloaded indexes before it measures anything.
