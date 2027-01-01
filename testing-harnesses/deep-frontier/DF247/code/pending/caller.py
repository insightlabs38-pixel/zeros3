sub('call, s, closeStore, err := recordsCaller(cmd, op, q, body, *dir,','call, s, closeStore, err := recordsCaller(cmd, op, q, &body, *dir,')
sub('s.RecordsExport(w, arg[0], *base, *gen)','s.RecordsExport(w, arg[0], base, *gen)')
sub('''	err = recordsCommand(cmd, *out, call, export)
	if cerr''','''	if query != nil {
		err = queryPages(query, os.Stdout, func(b []byte) (json.RawMessage, error) { body = b; return call() })
	} else {
		err = recordsCommand(cmd, *out, call, export)
	}
	if cerr''')
sub('''// begin with it, as with volume and tree create.
func recordsCaller(cmd, op string, q url.Values, body []byte, dir''','''// begin with it, as with volume and tree create. Each call sends the body as it is then.
func recordsCaller(cmd, op string, q url.Values, body *[]byte, dir''')
i=cur.index('func recordsCaller('); j=cur.index('\n}\n',i)
f=cur[i:j].replace('method, path, body, nil)','method, path, *body, nil)').replace('op, q.Encode(), body)','op, q.Encode(), *body)')
f=f.replace('''	writes := method != "GET"
''','''	var only struct {
		Plan bool `json:"plan"`
	}
	writes := method != "GET" && op != "POST query" && !(op == "POST merge" && json.Unmarshal(*body, &only) == nil && only.Plan)
''')
cur=cur[:i]+f+cur[j:]
cur=cur.replace('method+" index-"+cmd, q, body, *dir, online, false)','method+" index-"+cmd, q, &body, *dir, online, false)')
# both DF244 and DF245 took the flag loop out into a function of the same name and body: one stays
c='// recordsArgs parses flags'
i=cur.index(c); j=cur.index('\n}\n',i)+4
if cur.count(c)==2: cur=cur[:i]+cur[j:]
sub('if err := cmp.Or(ctx.Err(), next.plain(false)); err != nil {','if err := cmp.Or(ctx.Err(), head.plain(false), next.plain(false)); err != nil {')
