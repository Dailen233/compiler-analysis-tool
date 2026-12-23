<script setup lang="ts">
import { onMounted, onUnmounted, useTemplateRef, watch } from 'vue'
import { EditorState, RangeSetBuilder, StateEffect, StateField } from '@codemirror/state'
import {
  Decoration,
  type DecorationSet,
  EditorView,
  ViewPlugin,
  type ViewUpdate,
  highlightActiveLine,
  keymap,
  lineNumbers,
  placeholder,
} from '@codemirror/view'
import { defaultKeymap, history, historyKeymap } from '@codemirror/commands'

const props = defineProps<{
  modelValue: string
  placeholderText?: string
  errorLine?: number
  highlightNonterminal?: string
}>()

const emit = defineEmits<{
  'update:modelValue': [value: string]
  run: []
}>()

const containerRef = useTemplateRef<HTMLDivElement>('container')
let view: EditorView | null = null
let syncingFromProp = false

// 真实 CFG 语法高亮插件（区分非终结符、产生式箭头/分隔符、ε、保留符号 # 与终结符）
const markNT = Decoration.mark({ class: 'cm-cfg-nt' })
const markOp = Decoration.mark({ class: 'cm-cfg-op' })
const markEps = Decoration.mark({ class: 'cm-cfg-eps' })
const markTerm = Decoration.mark({ class: 'cm-cfg-term' })
const markIllegal = Decoration.mark({ class: 'cm-cfg-illegal' })

function buildCfgSyntaxDecorations(doc: EditorState['doc']): DecorationSet {
  const nonterminals = new Set<string>()
  for (let ln = 1; ln <= doc.lines; ln++) {
    const text = doc.line(ln).text
    const arrowIdx = text.includes('->') ? text.indexOf('->') : text.indexOf('→')
    if (arrowIdx > 0) {
      const lhs = text.slice(0, arrowIdx).trim()
      if (lhs && !lhs.includes(' ') && lhs !== 'ε' && lhs !== '#') {
        nonterminals.add(lhs)
      }
    }
  }

  const builder = new RangeSetBuilder<Decoration>()
  const tokenRegex = /->|→|\||\S+/g

  for (let ln = 1; ln <= doc.lines; ln++) {
    const line = doc.line(ln)
    let match: RegExpExecArray | null
    tokenRegex.lastIndex = 0
    while ((match = tokenRegex.exec(line.text)) !== null) {
      const tok = match[0]
      const from = line.from + match.index
      const to = from + tok.length
      if (tok === '->' || tok === '→' || tok === '|') {
        builder.add(from, to, markOp)
      } else if (tok === 'ε') {
        builder.add(from, to, markEps)
      } else if (tok === '#') {
        builder.add(from, to, markIllegal)
      } else if (nonterminals.has(tok)) {
        builder.add(from, to, markNT)
      } else {
        builder.add(from, to, markTerm)
      }
    }
  }
  return builder.finish()
}

const cfgHighlightPlugin = ViewPlugin.fromClass(
  class {
    decorations: DecorationSet
    constructor(v: EditorView) {
      this.decorations = buildCfgSyntaxDecorations(v.state.doc)
    }
    update(u: ViewUpdate) {
      if (u.docChanged) {
        this.decorations = buildCfgSyntaxDecorations(u.state.doc)
      }
    }
  },
  { decorations: (v) => v.decorations },
)

// 真实行级诊断与产生式定位高亮
const setDiagnosticEffect = StateEffect.define<{
  errorLine?: number
  highlightNonterminal?: string
}>()

const errorLineDeco = Decoration.line({ class: 'cm-diag-error-line' })
const locateLineDeco = Decoration.line({ class: 'cm-diag-locate-line' })

const diagnosticLineField = StateField.define<DecorationSet>({
  create() {
    return Decoration.none
  },
  update(decos, tr) {
    for (const effect of tr.effects) {
      if (effect.is(setDiagnosticEffect)) {
        const builder = new RangeSetBuilder<Decoration>()
        const { errorLine, highlightNonterminal } = effect.value
        const matchedLines = new Map<number, Decoration>()

        if (highlightNonterminal) {
          for (let ln = 1; ln <= tr.state.doc.lines; ln++) {
            const text = tr.state.doc.line(ln).text
            const arrowIdx = text.includes('->') ? text.indexOf('->') : text.indexOf('→')
            if (arrowIdx > 0 && text.slice(0, arrowIdx).trim() === highlightNonterminal) {
              matchedLines.set(ln, locateLineDeco)
            }
          }
        }
        if (errorLine && errorLine >= 1 && errorLine <= tr.state.doc.lines) {
          matchedLines.set(errorLine, errorLineDeco)
        }
        const sortedLines = [...matchedLines.keys()].sort((a, b) => a - b)
        for (const ln of sortedLines) {
          const line = tr.state.doc.line(ln)
          builder.add(line.from, line.from, matchedLines.get(ln)!)
        }
        return builder.finish()
      }
    }
    return decos.map(tr.changes)
  },
  provide: (f) => EditorView.decorations.from(f),
})

const editorTheme = EditorView.theme({
  '&': {
    height: '100%',
    backgroundColor: 'var(--bg-code)',
    color: 'var(--text-primary)',
    fontFamily: 'var(--font-mono)',
    fontSize: '12.5px',
  },
  '.cm-scroller': {
    overflow: 'auto',
    fontFamily: 'var(--font-mono)',
    lineHeight: '1.65',
  },
  '.cm-content': {
    padding: '10px 0',
    caretColor: 'var(--accent)',
  },
  '.cm-line': {
    padding: '0 12px',
  },
  '.cm-gutters': {
    backgroundColor: 'var(--bg-subtle)',
    color: 'var(--text-faint)',
    borderRight: '1px solid var(--border-subtle)',
    minWidth: '36px',
    fontVariantNumeric: 'tabular-nums',
  },
  '.cm-activeLineGutter': {
    backgroundColor: 'var(--bg-hover)',
    color: 'var(--text-secondary)',
  },
  '.cm-activeLine': {
    backgroundColor: 'var(--bg-hover)',
  },
  '&.cm-focused': {
    outline: 'none',
  },
  '.cm-selectionBackground, ::selection': {
    backgroundColor: 'var(--accent-soft)',
  },
  '.cm-placeholder': {
    color: 'var(--text-faint)',
  },
  '.cm-cfg-nt': {
    color: 'var(--cfg-nt)',
    fontWeight: '600',
  },
  '.cm-cfg-op': {
    color: 'var(--cfg-op)',
    fontWeight: '600',
  },
  '.cm-cfg-eps': {
    color: 'var(--cfg-eps)',
    fontStyle: 'italic',
    fontWeight: '600',
  },
  '.cm-cfg-term': {
    color: 'var(--cfg-term)',
  },
  '.cm-cfg-illegal': {
    color: 'var(--err-text)',
    backgroundColor: 'var(--err-bg)',
    borderRadius: '3px',
    padding: '0 2px',
  },
  '.cm-diag-error-line': {
    backgroundColor: 'var(--err-bg)',
    boxShadow: 'inset 3px 0 0 var(--err-text)',
  },
  '.cm-diag-locate-line': {
    backgroundColor: 'var(--accent-soft)',
    boxShadow: 'inset 2px 0 0 var(--accent)',
  },
})

function syncDiagnostics(scrollErrorIntoView = false) {
  if (!view) return
  const effects = [
    setDiagnosticEffect.of({
      errorLine: props.errorLine,
      highlightNonterminal: props.highlightNonterminal,
    }),
  ]
  if (scrollErrorIntoView && props.errorLine && props.errorLine >= 1 && props.errorLine <= view.state.doc.lines) {
    const line = view.state.doc.line(props.errorLine)
    view.dispatch({
      effects: [...effects, EditorView.scrollIntoView(line.from, { y: 'center' })],
    })
    return
  }
  view.dispatch({ effects })
}

function insertText(text: string) {
  if (!view) return
  const { from, to } = view.state.selection.main
  view.dispatch({
    changes: { from, to, insert: text },
    selection: { anchor: from + text.length },
  })
  view.focus()
}

defineExpose({ insertText })

onMounted(() => {
  if (!containerRef.value) return
  const state = EditorState.create({
    doc: props.modelValue,
    extensions: [
      lineNumbers(),
      highlightActiveLine(),
      history(),
      editorTheme,
      cfgHighlightPlugin,
      diagnosticLineField,
      placeholder(props.placeholderText ?? "例如：\nE -> T E'\nE' -> + T E' | ε"),
      keymap.of([
        {
          key: 'Mod-Enter',
          run: () => {
            emit('run')
            return true
          },
        },
        ...defaultKeymap,
        ...historyKeymap,
      ]),
      EditorView.updateListener.of((update) => {
        if (update.docChanged && !syncingFromProp) {
          emit('update:modelValue', update.state.doc.toString())
        }
      }),
    ],
  })
  view = new EditorView({
    state,
    parent: containerRef.value,
  })
  syncDiagnostics(Boolean(props.errorLine))
})

watch(
  () => props.modelValue,
  (next) => {
    if (!view) return
    const current = view.state.doc.toString()
    if (next === current) return
    syncingFromProp = true
    view.dispatch({
      changes: { from: 0, to: current.length, insert: next },
    })
    syncingFromProp = false
    syncDiagnostics(false)
  },
)

watch(
  () => [props.errorLine, props.highlightNonterminal] as const,
  ([nextErr], [prevErr]) => {
    syncDiagnostics(Boolean(nextErr && nextErr !== prevErr))
  },
)

onUnmounted(() => {
  view?.destroy()
  view = null
})
</script>

<template>
  <div ref="container" class="cm-host" :class="{ 'has-error': Boolean(errorLine) }" data-testid="grammar-editor" />
</template>

<style scoped>
.cm-host {
  width: 100%;
  height: 100%;
  min-height: 140px;
  border: 1px solid var(--border-subtle);
  border-radius: var(--radius-md);
  overflow: hidden;
  transition: border-color 150ms ease-out;
}

.cm-host:focus-within {
  border-color: var(--accent);
  box-shadow: 0 0 0 2px var(--accent-ring);
}

.cm-host.has-error {
  border-color: var(--err-border);
}
</style>
