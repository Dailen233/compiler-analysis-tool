package main

import (
    "encoding/json"
    "io"
    "log"
    "net/http"
    "os"
    "time"

    "github.com/Dailen233/compiler-analysis-tool/backend/analysis"
)

type Request struct {
    Grammar string `json:"grammar"`
    Input string `json:"input"`
    Method string `json:"method"`
}
type Response struct {
    Grammar analysis.Grammar `json:"grammar"`
    Result any `json:"result,omitempty"`
    Trace *analysis.Trace `json:"trace,omitempty"`
    InputError string `json:"inputError,omitempty"`
    Error string `json:"error,omitempty"`
}
func reply(w http.ResponseWriter,status int,value any){
    w.Header().Set("Content-Type","application/json; charset=utf-8")
    w.WriteHeader(status)
    _=json.NewEncoder(w).Encode(value)
}
func run(w http.ResponseWriter,r *http.Request){
    if r.Method!="POST"{reply(w,405,map[string]string{"error":"POST required"});return}
    r.Body=http.MaxBytesReader(w,r.Body,1<<20)
    dec:=json.NewDecoder(r.Body)
    dec.DisallowUnknownFields()
    var req Request
    if err:=dec.Decode(&req);err!=nil{reply(w,400,map[string]string{"error":err.Error()});return}
    var extra any
    if dec.Decode(&extra)!=io.EOF{reply(w,400,map[string]string{"error":"请求必须只包含一个 JSON 对象"});return}
    g,err:=analysis.ParseGrammar(req.Grammar)
    if err!=nil{reply(w,400,Response{Error:err.Error()});return}
    resp:=Response{Grammar:g}
    if len(g.Productions)>200||len(g.Nonterminals)>100||len(g.Terminals)>150{reply(w,400,Response{Error:"基线规模限制：200 条产生式、100 个非终结符、150 个终结符"});return}
    if req.Method=="factor"{resp.Result=analysis.Factor(g);reply(w,200,resp);return}
    if req.Method=="left-recursion"{resp.Result=analysis.EliminateLeftRecursion(g);reply(w,200,resp);return}
    toks,err:=g.Tokens(req.Input)
    if err!=nil{resp.InputError=err.Error()}
    if len(toks)>1000{resp.InputError="输入 token 超过 1000 上限"}
    switch req.Method{
    case "ll1":
        result:=analysis.LL1(g);resp.Result=result
        if resp.InputError==""{tr:=analysis.ParseLL1(g,result,toks);resp.Trace=&tr}
    case "operator":
        result:=analysis.Operator(g);resp.Result=result
        if resp.InputError==""{tr:=analysis.ParseOperator(g,result,toks);resp.Trace=&tr}
    case "lr0":
        result:=analysis.LR0(g);resp.Result=result
        if resp.InputError==""{tr:=analysis.ParseLR0(result,toks);resp.Trace=&tr}
    default:reply(w,400,Response{Error:"method 必须为 ll1、operator、lr0、factor 或 left-recursion"});return
    }
    reply(w,200,resp)
}
func main(){
    addr:=os.Getenv("COMPILER_ADDR");if addr==""{addr="127.0.0.1:8081"}
    mux:=http.NewServeMux()
    mux.HandleFunc("/api/health",func(w http.ResponseWriter,r *http.Request){reply(w,200,map[string]string{"status":"ok"})})
    mux.HandleFunc("/api/analyze",run)
    server:=&http.Server{Addr:addr,Handler:mux,ReadHeaderTimeout:5*time.Second}
    log.Printf("Compiler Analysis API: http://%s",addr)
    log.Fatal(server.ListenAndServe())
}
