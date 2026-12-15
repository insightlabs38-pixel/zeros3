# MA3782: independent DF108/109 owner gate
All 377 Go/module blobs match the DF108/109 close exactly; only
five changed versus prior owner. The native Git fixture also matches its
immutable SHA. Seven focused normal groups and six race groups passed,
with no skips. Both Linux amd64 and arm64 builds completed and are
digest-attested. Go fixture builds use explicit no-VCS metadata through a
local compiler launcher, not modified fixture code. Three setup attempts
that skipped executable tests are retained, not counted. The race
lifecycle took 249 seconds. Upstream's separate full validation was not
repeated. This is an unmodified baseline qualification, not an audit patch.
