# Follow-ons

- Do not close the leader's channel as a substitute for a return. It
  owns the synchronous dispatcher until all slices finish.
- DeleteObjects and projection mutation handlers read all results after
  a single enqueue call. Keep compound submissions behind an all-done
  barrier even if their requests fall into multiple slices.
- Retain existing panic poisoning and unknown-result handling for
  unfinished requests. Never mutate the outcome of a released request.
- Test first two conservative notification policies and reject both if
  throughput or ambient tail degrades materially. Mixed grouped frames
  are a separate, higher-risk idea; do not conflate with notification.
