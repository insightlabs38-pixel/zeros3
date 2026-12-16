# MA4096: no duplicate verified record loads within these model ranges

Three actual BF16 fixtures, three plane widths, three query bands
and 351 synchronous requests per pass on ext4. Both ordinary and
race observed 704 source fetch events, exactly matching the source
close accounting. No requested range loaded a verified identity
twice. None had more than one observed source. The underlying exact
range bytes matched and the measured byte totals reproduce MA4058.

A second request-local verified-record entry would have no savings
on this trace. This says nothing about reuse between successive
requests; model cache was disabled for the measured requests.
The remaining source-byte inflation is not explained by repeats
within the calls. MA4122 changes physical descriptor record geometry
without narrowing the decoded planes and tests the exact storage
vs sparse proof tradeoff, rather than adding another cache.
