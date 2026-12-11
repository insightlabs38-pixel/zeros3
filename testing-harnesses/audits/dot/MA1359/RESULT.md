# MA1359: signed LIST remains exact through actual pack retirement

Each mode used the same fully populated source, low descriptor
limit, and test-only credentials on local loopback. The native
maintenance pass paused after publishing the new locator view
and before retirement of old pack files. Three signed LISTs
completed while it was paused; sixteen more ran after release,
then an additional stable LIST and deep verification.

All 42 signed pages were byte-identical to their pre-maintenance
reference. The original and grouped modes each retired eight
packs and wrote one. No serving descriptor references remained
after the requests. This exercises live maintenance and actual
pack changes, not a timing guarantee; the signed performance
measurement is MA1357. The clean candidate also needs its own
pagination, delimiter, encoding, race and build checks.
