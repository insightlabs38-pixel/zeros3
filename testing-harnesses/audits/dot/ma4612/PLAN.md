# MA4612: retain the bundle trailer in a bounded ring
For the bundle case (which really needs trailer inspection), replace
the temporary append-and-shift tail with a one-MiB ring in an
isolated proof probe. Streaming SHA remains full and independent;
extract only the footer and actual trailer, including wraparound.
Compare exact bytes across native writer fragment sizes, then actual
signed native bundle verification and allocation. This is distinct
from avoiding a trailer entirely on plain packs in MA4610.
