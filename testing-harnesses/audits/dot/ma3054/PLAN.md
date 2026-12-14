# MA3054 · Dictionary index: drop dead gram keys and allocate the filter on demand

The base scan never needs a gram once the occurrence cap made it
common. Removing the key should preserve every candidate and avoid
a second map. Independently, no filter is needed if no literal window
reaches six bytes. Test exact need lists, segments, envelopes and copy
layouts. Use both capped-common and mostly-unique inputs plus
all-copy and short-literal controls. No change to scoring or formats.
