# MA170: independent follower notifications after successful apply

Preview on MA169 only. No new format or journal changes. Compare existing
end-of-drain policy, early successful multipart-only followers, and
early successful independent root plus multipart followers. Never
advance the synchronous leader, any compound request, terminal/serial
requests, or failed outcomes. Preserve exact journal order; on later
panic, poison and fail unresolved work only, with no write or second
close of a released request. Test native mixed tails, rollback, replay,
signed requests and exact panic receipt. Retain only evidence-supported
code; do not enable by default on the basis of synthetic latency.
