# MA4410: avoid full bitmap clears for short closures in wide tables
Confront the MA4392 whole-bitmap candidate with much larger active rosters
and small touched closures. Keep fixed bitmaps and stencil clearing as
separate controls, compare exact callback order and enforce scratch bounds.
Use 8,192–262,144 roster rows, 5 to 65,535 observed records and independent
warm pairings. No claim of runtime benefit in a database before the native
authority control and a clean stamp.
