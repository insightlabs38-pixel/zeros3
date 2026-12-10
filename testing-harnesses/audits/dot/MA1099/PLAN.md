# MA1099: directly parse compact metadata on a miss (staged)

Retain the existing checked recipe grammar and one-pass validation; in the compact serving lane emit the compact segment rows from the parser, avoiding the intermediate full segment array. Compare cold parse allocation, native hard-window parity, and actual signed compact hits vs the MA1098 convert-after-validation path. Leave normal parser users, explicit layouts and production caches unchanged until qualified.
