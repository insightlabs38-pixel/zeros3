# MA3054 · Lower dictionary-index build cost with exact decisions

Removing a gram from the index when it becomes too common avoids a
second map lookup on the base scan. Repeated and mixed fixtures used
53% and 26% less builder CPU respectively, lower in all six pairs
each, while mostly-unique CPU stayed near A/A. Computing the first
filter on demand avoided a 2 MiB allocation per call when there were
no six-byte literal grams. Ordinary literal-control timing was mixed.

All 15 variant/fixture combinations matched dictionary need lists,
segments, envelope bytes, references and layouts. These timings are
for the builder only. MA3059 measures both changes together in whole
frame encode, without mixing in the MA3052 writer reset.
