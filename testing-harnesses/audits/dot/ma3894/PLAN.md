# MA3894: clean wide-only reconstruction numeric ordering
MA3872 measured stable exact rank with fewer temporary bytes and all
five timing wins at 4,096 and 32,768 pieces in both pin layouts.
Keep only numeric-key sorting at and above 4,096, and retain stock
for smaller or inconsistent families. No cross-cluster or locator
estimator changes. Qualify the exact threshold, both pin modes, repeated
ordinary/race rank and real relocation/verification, producer,
linux/amd64+arm64 and inverse. Wide timing remains an isolated
planner measurement, not whole-maintenance speed or requests.
