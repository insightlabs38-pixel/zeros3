# LR858 · Identify one exact source of joint-placement pack underpricing

DF95's owner reported that its experimental joint-placement estimate
underpriced packed bytes. The estimator in DF95/96-close always folds
the last residual into the previous pack. The finalizer's ordered
batching makes the residual its own pack when its raw size reaches the
minimum (one eighth of target). This can add framing and a physical
extent. When smaller, the real branch still merges or defers that tail.

The isolated model uses the same record prices and order on both sides
and checks 4,096 cases plus an explicit boundary. Pricing the separate
tail matches the independent batching oracle. We do not attribute all
of the observed bias to this branch: tiers, locality, actual encoding
and old-copy retention are outside the model. MA3130 is the native
ordered proof; decisions still require an applied holdout.

Stock underpriced 1,430 of 4,096 modeled cases (34.9%). The largest
difference was 8 KiB on the 64 MiB path. This is a shape replay, not
a prevalence estimate for real stores.
