# MA4618: ordered live/released registry validation

Clean DF119/120 patch removes only the membership map from validation:
the live list is individually validated and proved sorted first, then
the released list is checked against a monotonic cursor in the live
list. Ordering, first refusal, chain fields and registry wire bytes
are unchanged. This does not include a capacity or mutation change.

MA4592 independently measured zero map allocation versus 3.49 MB on
a 32,768-live plus 4,096-release catalog; isolated validation median
7.98→3.69 ms. Not a whole registry transaction speed claim. The
candidate passed ten existing DF119/DF38 affected groups normally and
under race, including release/takeover interruption hooks, both Linux builds,
one producer stamp and exact forward and inverse checks.
