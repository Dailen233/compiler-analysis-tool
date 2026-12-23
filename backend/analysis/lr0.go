package analysis

import (
    "fmt"
    "sort"
    "strconv"
    "strings"
)

type Item struct {
    Production int `json:"production"`
    Dot int `json:"dot"`
}
type Transition struct {
    From int `json:"from"`
    Symbol string `json:"symbol"`
    To int `json:"to"`
}
type LR0Result struct {
    Augmented []Production `json:"productions"`
    States [][]Item `json:"states"`
    Transitions []Transition `json:"transitions"`
    Action map[int]map[string][]string `json:"action"`
    Goto map[int]map[string]int `json:"goto"`
    Conflicts []string `json:"conflicts"`
    Valid bool `json:"valid"`
    Error string `json:"error,omitempty"`
}
func closure(ps []Production, nts Set, seeds []Item) []Item {
    seen:=map[Item]bool{}
    items:=[]Item{}
    push:=func(i Item){if !seen[i]{seen[i]=true;items=append(items,i)}}
    for _,i:=range seeds{push(i)}
    for k:=0;k<len(items);k++{
        i:=items[k];p:=ps[i.Production]
        if i.Dot>=len(p.Right){continue}
        s:=p.Right[i.Dot];if !nts[s]{continue}
        for n,q:=range ps{if q.Left==s{push(Item{n,0})}}
    }
    sort.Slice(items,func(a,b int)bool{if items[a].Production!=items[b].Production{return items[a].Production<items[b].Production};return items[a].Dot<items[b].Dot})
    return items
}
func itemKey(items []Item)string{
    var b strings.Builder
    for _,i:=range items{fmt.Fprintf(&b,"%d:%d;",i.Production,i.Dot)}
    return b.String()
}
func LR0(g Grammar) LR0Result {
    start:=g.Start+"'"
    for g.IsNT(start)||contains(g.Terminals,start){start+="'"}
    ps:=append([]Production{{start,[]string{g.Start}}},g.Productions...)
    nts:=Set{}
    for _,n:=range g.Nonterminals{nts.Add(n)}
    nts.Add(start)
    r:=LR0Result{Augmented:ps,States:[][]Item{},Transitions:[]Transition{},Action:map[int]map[string][]string{},Goto:map[int]map[string]int{},Conflicts:[]string{}}
    initial:=closure(ps,nts,[]Item{{0,0}})
    r.States=append(r.States,initial)
    known:=map[string]int{itemKey(initial):0}
    symbols:=append(clone(g.Terminals),g.Nonterminals...)
    for i:=0;i<len(r.States);i++{
        for _,s:=range symbols{
            seeds:=[]Item{}
            for _,it:=range r.States[i]{p:=ps[it.Production];if it.Dot<len(p.Right)&&p.Right[it.Dot]==s{seeds=append(seeds,Item{it.Production,it.Dot+1})}}
            if len(seeds)==0{continue}
            next:=closure(ps,nts,seeds)
            key:=itemKey(next)
            j,ok:=known[key]
            if !ok{
                if len(r.States)>=1000{r.Error="项目集超过 1000 状态限制";return r}
                j=len(r.States);known[key]=j;r.States=append(r.States,next)
            }
            r.Transitions=append(r.Transitions,Transition{i,s,j})
        }
    }
    for i:=range r.States{r.Action[i]=map[string][]string{};r.Goto[i]=map[string]int{}}
    put:=func(i int,s,a string){if !contains(r.Action[i][s],a){r.Action[i][s]=append(r.Action[i][s],a)}}
    terms:=append(clone(g.Terminals),End)
    for _,edge:=range r.Transitions {
        if g.IsNT(edge.Symbol){r.Goto[edge.From][edge.Symbol]=edge.To}else{put(edge.From,edge.Symbol,fmt.Sprintf("s%d",edge.To))}
    }
    for i,items:=range r.States{
        for _,it:=range items{
            p:=ps[it.Production]
            if it.Dot!=len(p.Right){continue}
            if it.Production==0{put(i,End,"acc")}else{for _,s:=range terms{put(i,s,fmt.Sprintf("r%d",it.Production))}}
        }
        for _,s:=range terms{if len(r.Action[i][s])>1{r.Conflicts=append(r.Conflicts,fmt.Sprintf("ACTION[%d,%s]: %v",i,s,r.Action[i][s]))}}
    }
    r.Valid=len(r.Conflicts)==0
    return r
}
func ParseLR0(r LR0Result,tokens []string) Trace {
    tr:=Trace{Steps:[]Step{}}
    states:=[]int{0};syms:=[]string{}
    input:=append(clone(tokens),End)
    snapshot:=func()[]string{
        out:=[]string{strconv.Itoa(states[0])}
        for i,s:=range syms{out=append(out,s,strconv.Itoa(states[i+1]))}
        return out
    }
    fail:=func(s string)Trace{tr.Fail(snapshot(),input,s);return tr}
    if !r.Valid{return fail("LR(0) 分析表存在冲突或未生成完整")}
    for step:=0;step<10000;step++{
        cell:=r.Action[states[len(states)-1]][input[0]]
        if len(cell)!=1{return fail("ACTION 无唯一动作")}
        act:=cell[0]
        if act=="acc"{tr.Add(snapshot(),input,"接受");tr.Accepted=true;return tr}
        n,err:=strconv.Atoi(act[1:]);if err!=nil{return fail("动作格式非法")}
        if act[0]=='s'{
            tr.Add(snapshot(),input,"移进 "+act)
            syms=append(syms,input[0]);states=append(states,n);input=input[1:]
        }else if act[0]=='r'{
            p:=r.Augmented[n];k:=len(p.Right)
            if k>len(syms){return fail("归约长度超出栈")}
            tr.Add(snapshot(),input,"归约 "+p.String())
            syms=syms[:len(syms)-k];states=states[:len(states)-k]
            next,ok:=r.Goto[states[len(states)-1]][p.Left];if !ok{return fail("GOTO 缺失")}
            syms=append(syms,p.Left);states=append(states,next)
        }else{return fail("未知动作")}
    }
    return fail("分析达到步数上限")
}
