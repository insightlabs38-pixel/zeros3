# MA4798: truthful CLI listener readiness, no protocol change

Stock prints a positive listening line outside its ListenAndServe
goroutine before there is a bind/TLS outcome, and logs :0 instead
of the assigned endpoint for ephemeral loopback fixtures. Go 1.27
Server.Serve invokes BaseContext after tracking the listener and,
on ServeTLS, after certificate/protocol setup. Use that existing
hook with the very same context.Background. Don't replace
ListenAndServe[ TLS ], change authentication, or alter shutdown
deadlines/error handling.

Verify real occupied port and invalid-TLS refusals, plain/TLS
ephemeral readiness, independently signed loopback ListBuckets,
exact bodies and clean SIGTERM. The reported line is not
a remote health check or a guarantee of all later requests.
