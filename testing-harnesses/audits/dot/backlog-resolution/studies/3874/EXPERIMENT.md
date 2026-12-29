# 3861 exact test-only build correction
Original actual native final extent paging reference failed compilation passing the embedded ftView value to a *ftView page helper. Preserve original source and failure. Address existing view in call, no behavioral or test change, exact same DF235-only native source and actual mixed inline/sparse page fixture. Re-run separately; no accepted slot.
