# MA1467: default sealing does not expose the tiny-context win in these controls

Three real ingest lifecycles used untouched 32 MiB segment targets and 8 MiB clean-close sealing thresholds. Both 192-member release subsets reopened with one active segment and no sealed pack. A manual final seal produced 382 libpng and 362 Pingora records per pack, well above the <=128-record guard. The 42.5 MiB long-object control produced two sealed packs on the default path and no eligible tiny-context pack. Ordinary object reads after reopen matched inputs.

This narrows the MA1465/MA1466 gains to small source packs other workflows actually produce (e.g. bounded maintenance, manual short seals, or retained tails). It does not measure steady production incidence, and does not justify making the rescue a default ingest step. Separately, two 512-record cohorts with existing profitable automatic contexts produced byte-identical complete packs through the guard; neither attempted the unrelated literal prefix.

The initial test attempt read the active segment as if it were a sealed pack; the corrected harness recognizes sealed filenames and counts active segments separately.
