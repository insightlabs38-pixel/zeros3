# MA1025: qualify bounded detached-DEFLATE key and packet scratch reuse

Select only MA1023's bounded cell-key scratch and local correction-packet scratch. Preserve token sequence, SHA key input, directory size, exact emitted corrections, page placement, score, format and source ownership. Do not include reusable coded page buffer. Extract reference key and packet encoders from the pinned baseline and compare each active cell and block on independent archive runs, then verify selected native candidate restores. Scope race, producer/descriptor, exact zero-fuzz replay, and the two Linux builds.
