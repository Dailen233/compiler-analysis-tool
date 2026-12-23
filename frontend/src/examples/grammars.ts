import type { AnalysisMethod } from '../types/api'

export interface GrammarExample {
  id: string
  label: string
  category: '合法示例' | '冲突与非法' | '文法变换'
  method: AnalysisMethod
  grammar: string
  input: string
  description: string
}

export const GRAMMAR_EXAMPLES: GrammarExample[] = [
  {
    id: 'll1-expr',
    label: 'LL(1) 算术表达式（合法）',
    category: '合法示例',
    method: 'll1',
    grammar: `E -> T E'
E' -> + T E' | ε
T -> F T'
T' -> * F T' | ε
F -> ( E ) | id`,
    input: 'id + id * id',
    description: '消除左递归后的经典算术表达式文法，满足 LL(1) 条件。',
  },
  {
    id: 'll1-expr-reject',
    label: 'LL(1) 算术表达式（非法输入拒绝）',
    category: '冲突与非法',
    method: 'll1',
    grammar: `E -> T E'
E' -> + T E' | ε
T -> F T'
T' -> * F T' | ε
F -> ( E ) | id`,
    input: 'id + * id',
    description: '文法合法但待分析串存在语法错误，预期返回 rejected。',
  },
  {
    id: 'll1-conflict',
    label: 'LL(1) 悬空 else 冲突文法',
    category: '冲突与非法',
    method: 'll1',
    grammar: `S -> i E t S S' | a
S' -> e S | ε
E -> b`,
    input: 'i b t a e a',
    description: "M[S', e] 存在 FIRST/FOLLOW 冲突，预期返回 inconclusive。",
  },
  {
    id: 'll1-left-rec',
    label: 'LL(1) 纯左递归文法（无表冲突）',
    category: '冲突与非法',
    method: 'll1',
    grammar: `S -> S a`,
    input: 'a',
    description: '预测表无单元格冲突但存在左递归，预期返回 inconclusive 并明确提示左递归。',
  },
  {
    id: 'op-expr',
    label: '算符优先 算术表达式',
    category: '合法示例',
    method: 'operator',
    grammar: `E -> E + T | T
T -> T * F | F
F -> ( E ) | id`,
    input: 'id + id * id',
    description: '经典算符优先表达式文法，展示 FIRSTVT/LASTVT 与句柄归约。',
  },
  {
    id: 'op-list',
    label: '算符优先 括号列表文法',
    category: '合法示例',
    method: 'operator',
    grammar: `S -> ( L ) | a
L -> L , S | S`,
    input: '( a , ( a , a ) )',
    description: '嵌套括号列表算符优先文法。',
  },
  {
    id: 'lr0-cc',
    label: 'LR(0) 经典无冲突文法',
    category: '合法示例',
    method: 'lr0',
    grammar: `S -> C C
C -> c C | d`,
    input: 'c d d',
    description: '7 个项目集状态的经典无冲突 LR(0) 文法。',
  },
  {
    id: 'lr0-conflict',
    label: 'LR(0) 表达式移进/归约冲突',
    category: '冲突与非法',
    method: 'lr0',
    grammar: `E -> E + T | T
T -> T * F | F
F -> ( E ) | id`,
    input: 'id + id',
    description: '经典表达式文法在 LR(0) 下存在移进/归约冲突，预期返回 inconclusive。',
  },
  {
    id: 'transform-lr',
    label: '左递归消除（间接左递归）',
    category: '文法变换',
    method: 'left-recursion',
    grammar: `S -> A a | b
A -> A c | S d | ε`,
    input: '',
    description: '标准有序替换消除间接左递归并保持语言等价。',
  },
  {
    id: 'transform-factor',
    label: '左公因子提取（多级前缀）',
    category: '文法变换',
    method: 'factor',
    grammar: `S -> a b c | a b d | a e | a`,
    input: '',
    description: '迭代提取多级最长公共左前缀，保留空后缀 ε。',
  },
  {
    id: 'invalid-grammar',
    label: '非法文法诊断示例',
    category: '冲突与非法',
    method: 'll1',
    grammar: `S -> a |
A -> #`,
    input: 'a',
    description: '触发后端 HTTP 400 文法解析错误诊断。',
  },
]
