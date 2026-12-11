# MA1264: context cancellation needed an explicit local body-close bridge

With pinned Go 1.27.0's ordinary HTTP transport and a deliberately
blocked local ReaderAt, the first protocol test did not return before
its two-second deadline in any of 12 trials. The source was released
safely by test cleanup; this was not an external endpoint test.

The corrected comparison preserves that initial receipt. In 12 race
runs the control still had not returned before manual Body.Close
after 30 ms, while adding a request-context AfterFunc to call
Body.Close let Do return directly on cancellation in all 12. In both
arms the source lease stayed alive and drained only after the blocked
ReaderAt was released. This supports one explicit bridge for this
body/protocol pair, not a promise about all transports, nor a way to
cancel a permanently blocked local source or reclaim its resources.
