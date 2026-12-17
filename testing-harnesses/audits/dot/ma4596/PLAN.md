# MA4596: copy a sorted registry during root insertion or removal, once
Compare ordinary cloning followed by insert/delete against directly
building the next immutable root slice. Keep the old generation
unchanged, preserve ordering, all remaining refs and the independent
release slice. Test genuine sealed struct identity and exact change
semantics across insertion/removal sites up to the current size cap.
This is a writer-side experiment; no registry format or commit change.
