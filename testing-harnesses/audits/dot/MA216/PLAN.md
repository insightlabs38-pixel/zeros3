# MA216: Reuse equal adjacent LIST XML field values within a request
Separate timestamp-to-millisecond-string reuse from ETag literal reuse,
alone and combined. Signed complete response equals SHA/length across
repeated identical object bodies and independent ETags, small, large and
folded pages. Count actual timestamp and ETag repetitions, qualify time
zones and millisecond boundaries, and don't assume a particular write mix.
Only request-local state; never omit manifest validation or change XML.
