# MA4336: defer exact URL-output reservation until the capacity matters
Two-stage sampled sizing avoids allocating based on a biased sample
but fails a negative sample with escape-heavy keys later. Compare
stock, exact positive sample, and at most one remaining-page count
triggered by insufficient capacity for a current long key. This
does not bypass any XML or URL escaping or modify request signer,
read path, manifest validation or current-error write behavior.
Use the exact same skewed panel as MA4322.
