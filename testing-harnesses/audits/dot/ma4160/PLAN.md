# MA4160: qualify the isolated short complete-frame Zstd reserve

After the MA4140 and independent real-frame MA4144 witnesses, preserve
the decoded history and match-position ring capacity bounds only, from
the pristine engine with one clean producer stamp. Complete ≤1 MiB
frames only; preserve advertised window, inherited coding, hash
width, all offsets, checksums, original bytes and generic restart
behavior. No changing unit Reader buffering, content limits, or
the separate sparse-key experiment. The validated entire frame
never indexes more positions than its total output bytes. Temp
slack is unnecessary when all those positions fit without aliasing.
Short history still preserves enough for the original window.

Before selecting a reusable patch, require authentic tiny Zstd SST
geometry (including actual modeled blocks) and official Zstd-generated
current cURL/nginx streams, short and multi-block, once large
no-effect and concatenated/generic input. All output bytes exact
normal/race, both Linux builds and byte-exact inverse. CPU numbers
from the earlier normal screening are not a general decoder speed claim.

The clean qualifier also opens actual seekable representation roots
for the cURL multi-block and nginx concatenated fixture. It checks
byte ranges across both proven-reach and full-window restart paths,
so moving the existing span constructor through a helper cannot
silently alter serialized restart behavior.
