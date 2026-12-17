# LR1206: Go time and floating-point holdout of the remote age bound

Extract the unmodified pinned validation and pricing functions, rather than reimplementing the model. Exercise duration rounding near 7 days, noninteger duration parameters, 3,650-day caps, zero and positive price parts, and very small positive storage prices alongside valid byte counts. Check fixed versus ambiguous ages. This is an exact scalar test of current Go code, not remote store behavior, cost advice or a policy patch. The ordering/provenance gate in LR1204 remains.
