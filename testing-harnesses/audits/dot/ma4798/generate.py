"""Move only the CLI readiness notice into net/http's existing listener hook."""
from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
orig='\tuseTLS := *tlsCert != ""\n\tgo func() {'
rep='''	useTLS := *tlsCert != ""
	// Serve calls BaseContext at the registered listener, after bind and
	// (for ServeTLS) after certificate and protocol configuration. The
	// default background context and both Serve entry points are unchanged.
	httpServer.BaseContext = func(listener net.Listener) context.Context {
		log.Printf("zeros3: listening on %s (store=%s, tls=%v)", listener.Addr(), *storeDir, useTLS)
		return context.Background()
	}
	go func() {'''
q='\n\tlog.Printf("zeros3: listening on %s (store=%s, tls=%v)", *addr, *storeDir, useTLS)\n'
assert s.count(orig)==s.count(q)==1
b.write_text(s.replace(orig,rep).replace(q,""))
