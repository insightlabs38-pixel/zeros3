"""Build a candidate keeping the exact canonical wire image for wide completions."""
import sys
from pathlib import Path
s=Path(sys.argv[1]).read_text()
a=s.index("type nsBatchRun struct")
z=s.index("\nfunc (req *nsBatchRequest) validate",a)
p=s[a:z]
def once(old,new):
    global p
    if p.count(old)!=1:raise SystemExit("owner drift "+old)
    p=p.replace(old,new,1)
once("reply *nsBatchReply // seq's reply; nil once done means it died without one",
     "reply any // *nsBatchReply or canonical []byte; nil if no completion")
once("exec func() nsBatchReply) (nsBatchReply, int, string, error)",
     "exec func() nsBatchReply) (any, int, string, error)")
if p.count("return nsBatchReply{},")!=6:raise SystemExit("unexpected failure exits")
p=p.replace("return nsBatchReply{},","return nil,")
once("var reply nsBatchReply","var reply any; var initialWire []byte")
once("r.reply = &reply", "r.reply = reply")
once("reply = exec()", """typed := exec()
    if len(typed.Items) >= 32 {
        if wire, err := json.Marshal(typed); err == nil {
            initialWire = wire
            // Avoid counting version IDs or error buffers that can have
            // other owners. Leave one page of headroom for heap rounding.
            if cap(wire)+4096 <= len(typed.Items)*int(unsafe.Sizeof(nsBatchOutcome{})) {
                reply = wire
                return
            }
        }
    }
    reply = &typed""")
once("\n\t\treturn reply, http.StatusOK, \"\", nil\n\tcase", "\n\t\tif initialWire != nil { return initialWire, http.StatusOK, \"\", nil }\n\t\treturn reply, http.StatusOK, \"\", nil\n\tcase")
once("return *reply, http.StatusOK", "return reply, http.StatusOK")
once("writeSyncJSON(w, http.StatusOK, reply)", """if wire, ok := reply.([]byte); ok {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusOK)
        _, _ = w.Write(wire)
        return
    }
    writeSyncJSON(w, http.StatusOK, reply)""")
out=s[:a]+p+s[z:]
if out.count("import (\n")!=1:raise SystemExit("import block drift")
out=out.replace("import (\n","import (\n\t\"unsafe\"\n",1)
Path(sys.argv[2]).write_text(out)
