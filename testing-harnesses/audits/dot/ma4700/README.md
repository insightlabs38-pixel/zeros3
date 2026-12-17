# MA4700 complete: canonical completion variant is exact; width rule held

Standalone experimental DF121/122 patch. The corrected variant passed
eight selected groups normally and under race, including exact signed
success/error replies at widths 1, 31, 32 and 128, three retries each,
unchanged committed state, and DF121 lost reply/epoch/crash controls.
Both Linux builds and exact inverse comparison passed.

This validates the representation and replay mechanics, not the decision
to select it by width. [MA4704](../ma4704/README.md) measured higher retained
heap when version strings or error bodies were already shared. Do not
adopt this width-only patch as a default. [MA4710](../ma4710/PLAN.md) tests
an independent guard based on actual wire capacity and owned rows.
