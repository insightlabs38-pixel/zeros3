# Price signed foreground turns during grouped multipart expiry
Keep 128 expired candidates and 16 signed HEAD / 16 durable PUT
requests per normal cohort. Begin foreground arrivals on the first
expiry journal barrier. Record actual overlap, actual durability
barriers, elapsed maintenance and separate read/write tails.
Rotate widths 1/8/16/32, with both native journal versions and
unmodified or explicitly delayed sync. Equal counts do not guarantee
overlap, so do not interpret zero-overlap timing as interference.

Verify every PUT after reopen, exact expiry cap/scope and the
cancellation boundary: cancel at the first active 16-frame
sync; the completed predecessor group is durable and the next
group is not started. Retry must converge in both formats.
No direct comparison to cloud storage without native evidence.
