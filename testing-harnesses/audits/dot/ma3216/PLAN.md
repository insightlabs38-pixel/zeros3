# MA3216: Native flat multipart roster churn

Use real engine types and compare the current sealed pagination logic
against an eager immutable base and a base with at most 32 exact
compound-tuple changes. Under Store.mu, take an immutable base plus a
copied edit snapshot; sort its edits outside the lock and merge request
pages. Rebuild only on cap overflow, never install a build against a
changed revision. Workload paths and membership come from real releases,
but local create/delete cadence is synthetic. Compare both stable and
churn traces under an exact native oracle. No production wiring, replay
or grouped-route claim; revisit actual mutation hooks only if the
measured tradeoff improves beyond the earlier eager-cache experiment.
