# MA2541: bind the existing native qualification to the official DF86/87 close

Both the integration branch and research/next now point to the owner's
3031590e6 close. Every one of the 354 root Go/module files has the same
Git object, mode and size as the already tested b51a46e7 preview, including
the exact engine. The Git trees themselves differ because the close changes
other files. The owner commit has the preview as its only parent.

The inputs for the previous exact-code tests did not change, so rerunning
them solely because of this documentation close would add no coverage.
The sealed MA2510 → MA2527 patch sequence therefore has the same exact
base engine. It remains a separate audit patch, not part of research/next.
This receipt does not claim other files are unchanged or repeat the
owner's official integration tests.
