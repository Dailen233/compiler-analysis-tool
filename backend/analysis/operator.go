package analysis

import (
    "fmt"
    "strings"
)
type OperatorResult struct {
    FirstVT map[string]Set `json:"firstVT"`
    LastVT map[string]Set `json:"lastVT"`
    Table map[string]map[string][]string `json:"table"`
    Conflicts []string `json:"conflicts"`
    Errors []string `json:"errors"`
    Valid bool `json:"valid"`
}
func Operator(g Grammar) OperatorResult {
    r:=OperatorResult{FirstVT:map[string]Set{},LastVT:map[string]Set{},Table:map[string]map[string][]string{},Conflicts:[]string{},Errors:[]string{}}
    for _,x:=range g.Nonterminals {r.FirstVT[x]=Set{};r.LastVT[x]=Set{}}
    for _,x:=range append(clone(g.Terminals),End) {r.Table[x]=map[string][]string{}}
    for _,p:=range g.Productions {
        if len(p.Right)==0 {r.Errors=append(r.Errors,"不允许空产生式: "+p.String())}
        for i:=0;i+1<len(p.Right);i++ {
            if g.IsNT(p.Right[i])&&g.IsNT(p.Right[i+1]) {r.Errors=append(r.Errors,"相邻非终结符: "+p.String())}
        }
    }
    for changed:=true;changed; {
        changed=false
        for _,p:=range g.Productions {
            n:=len(p.Right);if n==0{continue}
            left,right:=p.Right[0],p.Right[n-1]
            if g.IsNT(left) {
                if r.FirstVT[p.Left].Union(r.FirstVT[left]){changed=true}
                if n>=2&&!g.IsNT(p.Right[1])&&r.FirstVT[p.Left].Add(p.Right[1]){changed=true}
            } else if r.FirstVT[p.Left].Add(left){changed=true}
            if g.IsNT(right) {
                if r.LastVT[p.Left].Union(r.LastVT[right]){changed=true}
                if n>=2&&!g.IsNT(p.Right[n-2])&&r.LastVT[p.Left].Add(p.Right[n-2]){changed=true}
            } else if r.LastVT[p.Left].Add(right){changed=true}
        }
    }
    put:=func(a,b,rel string){if !contains(r.Table[a][b],rel){r.Table[a][b]=append(r.Table[a][b],rel)}}
    for _,p:=range g.Productions {
        for i,a:=range p.Right {
            if i+1<len(p.Right){
                b:=p.Right[i+1]
                if !g.IsNT(a)&&!g.IsNT(b){put(a,b,"=")}
                if !g.IsNT(a)&&g.IsNT(b){for _,x:=range r.FirstVT[b].Sorted(){put(a,x,"<")}}
                if g.IsNT(a)&&!g.IsNT(b){for _,x:=range r.LastVT[a].Sorted(){put(x,b,">")}}
            }
            if i+2<len(p.Right)&&!g.IsNT(a)&&g.IsNT(p.Right[i+1])&&!g.IsNT(p.Right[i+2]){put(a,p.Right[i+2],"=")}
        }
    }
    for _,x:=range r.FirstVT[g.Start].Sorted(){put(End,x,"<")}
    for _,x:=range r.LastVT[g.Start].Sorted(){put(x,End,">")}
    put(End,End,"=")
    for _,a:=range append(clone(g.Terminals),End){for _,b:=range append(clone(g.Terminals),End){
        if len(r.Table[a][b])>1{r.Conflicts=append(r.Conflicts,fmt.Sprintf("P[%s,%s]: %v",a,b,r.Table[a][b]))}
    }}
    r.Valid=len(r.Errors)==0&&len(r.Conflicts)==0
    return r
}
type opSymbol struct {terminal string; nts Set}
func opStack(stack []opSymbol) []string {
    out:=[]string{}
    for _,x:=range stack {if x.nts==nil{out=append(out,x.terminal)}else{out=append(out,"{"+strings.Join(x.nts.Sorted(),",")+"}")}}
    return out
}
func previousTerminal(stack []opSymbol, start int) int {
    for i:=start;i>=0;i-- {if stack[i].nts==nil{return i}}
    return -1
}
func unitClosure(g Grammar,s Set) {
    for changed:=true;changed; {
        changed=false
        for _,p:=range g.Productions{
            if len(p.Right)==1&&g.IsNT(p.Right[0])&&s[p.Right[0]]&&s.Add(p.Left){changed=true}
        }
    }
}
func ParseOperator(g Grammar,r OperatorResult,tokens []string) Trace {
    tr:=Trace{Steps:[]Step{}}
    stack:=[]opSymbol{{terminal:End}}
    input:=append(clone(tokens),End)
    fail:=func(msg string)Trace{tr.Fail(opStack(stack),input,msg);return tr}
    if !r.Valid{return fail("文法不满足算符优先条件")}
    for step:=0;step<10000;step++ {
        j:=previousTerminal(stack,len(stack)-1)
        if j<0{return fail("分析栈没有终结符")}
        a,b:=stack[j].terminal,input[0]
        if a==End&&b==End {
            if len(stack)==2&&stack[1].nts!=nil&&stack[1].nts[g.Start]{tr.Add(opStack(stack),input,"接受");tr.Accepted=true;return tr}
            return fail("未归约至开始符号")
        }
        rel:=r.Table[a][b]
        if len(rel)!=1{return fail(fmt.Sprintf("%s 与 %s 没有唯一优先关系",a,b))}
        if rel[0]=="<"||rel[0]=="=" {
            if b==End{return fail("不能移进结束标记")}
            tr.Add(opStack(stack),input,"移进 "+b+" ("+rel[0]+")")
            stack=append(stack,opSymbol{terminal:b});input=input[1:];continue
        }
        // 沿终结符关系向左搜索最左素短语的左边界。
        right:=j
        for {
            left:=previousTerminal(stack,right-1)
            if left<0{return fail("未找到句柄左边界")}
            boundary:=r.Table[stack[left].terminal][stack[right].terminal]
            if len(boundary)!=1{return fail("句柄内部优先关系缺失或冲突")}
            if boundary[0]=="<" {j=left+1;break}
            if boundary[0]!="=" {return fail("非法句柄边界")}
            right=left
        }
        handle:=stack[j:]
        candidates:=Set{}
        for _,p:=range g.Productions {
            if len(p.Right)!=len(handle){continue}
            if len(p.Right)==1&&g.IsNT(p.Right[0]){continue}
            match:=true
            for i,s:=range p.Right {
                if g.IsNT(s){if !handle[i].nts[s]{match=false;break}}else if handle[i].nts!=nil||handle[i].terminal!=s{match=false;break}
            }
            if match{candidates.Add(p.Left)}
        }
        if len(candidates)==0{return fail("句柄无法匹配产生式")}
        unitClosure(g,candidates)
        tr.Add(opStack(stack),input,"归约至 {"+strings.Join(candidates.Sorted(),",")+"}")
        stack=append(stack[:j],opSymbol{nts:candidates})
    }
    return fail("分析达到步数上限")
}
