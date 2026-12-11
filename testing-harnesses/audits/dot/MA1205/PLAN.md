# MA1205: separate GET-count gains from time-to-first-byte

If MA1202 observes meaningful same-bundle grouping, qualify a stream
under fixed alternate backend constraints, not an assumed WAN. Capture
GET counts/bytes, first response body byte, completion and wait for
all prefetch. Use 8 ms fixed GET delay with two or eight simultaneous
remote handlers, bundled and independent controls, recent held-out
archive plus both anchor archives. Split and aligned-union policies are
paired; shallow prefix is a no-remote control. Measure no connection
latency, varying bandwidth, or production cache behavior.
