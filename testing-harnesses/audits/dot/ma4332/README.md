# MA4332: clean monotone namespace seek only

Use the already-advanced candidate when it is at/after the
delimiter target; otherwise seek within its loaded page or take
the incumbent cross-page path. Never drop an already-observed
iterator error. No cursor-storage, pack reader or URL factor.

Exact old/new pages and consumed cursors over mixed path groups
and delimiters with overlay and checkpoint+overlay. Existing
signed delimiter continuation and type controls pass normal/race.
One pristine source stamp; Linux amd64 and arm64; byte-identical
patch and inverse. MA4320 measures lower allocated bytes in the
target layouts, not a proven CPU improvement.
