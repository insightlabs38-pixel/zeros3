from pathlib import Path
p=Path(__file__).resolve().parent/'src/zeros3.go'
s=p.read_text()
def one(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
x='func (r *remoteStore) do(ctx context.Context, op, method, rawURL string, body []byte, hdr map[string]string, handle func(*http.Response) error) error {'
one(x,x+'''
 return r.doProved(ctx, op, method, rawURL, body, "", hdr, handle)
}

// doProved lets an existing proof of the same owned body avoid rehashing it.
func (r *remoteStore) doProved(ctx context.Context, op, method, rawURL string, body []byte, payload string, hdr map[string]string, handle func(*http.Response) error) error {''')
one('''	payload := emptySHA256Hex
	if len(body) > 0 {
		sum := sha256.Sum256(body)
		payload = hex.EncodeToString(sum[:])
	}
	var last error''',''' if payload == "" {
  payload = emptySHA256Hex
  if len(body) > 0 {
   sum := sha256.Sum256(body)
   payload = hex.EncodeToString(sum[:])
  }
 }
 var last error''')
one('''func (r *remoteStore) put(ctx context.Context, key, query string, data []byte) (string, error) {
	var etag string
	err := r.do(ctx, "put "+key, http.MethodPut, r.objectURL(key, query), data, nil,''','''func (r *remoteStore) put(ctx context.Context, key, query string, data []byte) (string, error) {
 return r.putProved(ctx,key,query,data,"")
}

func (r *remoteStore) putProved(ctx context.Context,key,query string,data []byte,payload string)(string,error){
 var etag string
 err := r.doProved(ctx, "put "+key, http.MethodPut, r.objectURL(key, query), data, payload, nil,''')
one('''	h := sha256.New()
	if _, err := io.Copy(h, io.MultiReader(readers...)); err != nil {
		return size, 0, 0, err
	}
	sum := hex.EncodeToString(h.Sum(nil))''',''' var prepared []byte
 var sum string
 if len(g)==1 && size>0 && size<=remotePartBytes{
  prepared=make([]byte,size)
  if _,e:=io.ReadFull(readers[0],prepared);e!=nil{return size,0,0,e}
  digest:=sha256.Sum256(prepared)
  sum=hex.EncodeToString(digest[:])
 }else{
  h:=sha256.New()
  if _,e:=io.Copy(h,io.MultiReader(readers...));e!=nil{return size,0,0,e}
  sum=hex.EncodeToString(h.Sum(nil))
 }''')
one('''	for _, r := range readers {
		r.(io.Seeker).Seek(0, io.SeekStart)
	}
	fireTestHook(hookRemoteBeforeUpload)
	if err := rs.upload(ctx, key, io.MultiReader(readers...), size); err != nil {
		return size, 0, 0, err
	}''',''' if prepared==nil{
  for _,r:=range readers{r.(io.Seeker).Seek(0,io.SeekStart)}
 }
 fireTestHook(hookRemoteBeforeUpload)
 var uploadErr error
 if prepared!=nil{
  _,uploadErr=rs.putProved(ctx,key,"",prepared,sum)
 }else{
  uploadErr=rs.upload(ctx,key,io.MultiReader(readers...),size)
 }
 if uploadErr!=nil{return size,0,0,uploadErr}''')
p.write_text(s)
