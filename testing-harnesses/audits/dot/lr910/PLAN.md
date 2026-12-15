# LR910: native price for adjacent LZRC payload reads

Compare the same jobs read individually versus bounded
64 KiB strictly adjacent acquisition. Hold selection,
decode and output fixed; no new format and no gap reads.
Abort the advisory group on an injected failed fetch and
verify demand fallback. Track envelope calls separately
from actual CAS piece fetches and fetched bytes after open.
Use DF29 actual JSON and relocation delta envelopes and a
no-LZRC control, whole and two served-size sparse ranges.
No production patch based on a geometry model alone.
