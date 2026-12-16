# MA4382: clean sparse-retired pack usage artifact

Only take the narrow MA4378 factor when at least one eighth of
the current pack slots are gone; preserve the stock control
otherwise. Compare old/new on real pack metadata and independent
reachability counts, using isolated snapshot masks (no actual
retirement or layout change), exact signed GETs, normal/race,
two Linux builds, a single stamp and patch/inverse. Does not
change how any pack is selected or when it is retired.
