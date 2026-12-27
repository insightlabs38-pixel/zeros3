from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
mark='func decisionAsk(ctx context.Context, cfg syncClientConfig, req DecisionRequest) (res DecisionReply, err error) {\n\tbody, err := json.Marshal(req)'
assert s.count(mark)==1
new='''// decisionRoundWire carries a private immutable encoding for one round.
// The typed request remains the transport/test seam, including any wrapper
// that changes it. Never recycle this body's storage: an HTTP transport may
// still own a reader after the round has collected a majority.
type decisionRoundWireKey struct{}
type decisionRoundWire struct {
	req DecisionRequest
	body []byte
}

func decisionShareRound(ctx context.Context, req DecisionRequest, n int) context.Context {
	if n < 3 || len(req.Value) < 4096 {
		return ctx
	}
	snapshot := req
	snapshot.Value = bytes.Clone(req.Value)
	body, err := json.Marshal(snapshot)
	if err != nil {
		return ctx // keep the ordinary per-member error path and accounting
	}
	return context.WithValue(ctx, decisionRoundWireKey{}, &decisionRoundWire{snapshot,body})
}

func decisionRoundBody(ctx context.Context, req DecisionRequest) ([]byte, error) {
	if wire, _ := ctx.Value(decisionRoundWireKey{}).(*decisionRoundWire); wire != nil && reflect.DeepEqual(req, wire.req) {
		return wire.body, nil
	}
	return json.Marshal(req)
}

func decisionAsk(ctx context.Context, cfg syncClientConfig, req DecisionRequest) (res DecisionReply, err error) {
	body, err := decisionRoundBody(ctx, req)'''
s=s.replace(mark,new,1)
m='\treq.Known = sum\n\task := c.ask'
assert s.count(m)==1
s=s.replace(m,'\treq.Known = sum\n\tctx = decisionShareRound(ctx, req, n)\n\task := c.ask',1)
Path(sys.argv[2]).write_text(s)
