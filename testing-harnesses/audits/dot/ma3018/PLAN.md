# MA3018 · Cancel unnecessary peer reads when object A fails

DF93 starts both signed descriptor reads together but always
joins B before returning A's error, even though B cannot
change the result. Propagate a request context to B and cancel
it on A failure without waiting for a slow reply. Leave success
and B-only failure behavior and deterministic error attribution
unchanged. Test an authenticated A missing-object response and
two local B delay points (before headers and partway through a
body), including evidence that the canceled request is released.
No changes to wire data, credentials or successful read ordering.
