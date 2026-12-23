<script setup lang="ts">
import { X } from 'lucide-vue-next'

defineProps<{
  open: boolean
}>()

const emit = defineEmits<{
  close: []
}>()
</script>

<template>
  <div v-if="open" class="modal-backdrop" role="dialog" aria-modal="true" aria-label="语法与使用说明" @click.self="emit('close')">
    <div class="modal-card">
      <div class="modal-head">
        <strong>文法输入规范与快捷键</strong>
        <button type="button" class="icon-close" aria-label="关闭帮助" @click="emit('close')">
          <X :size="16" />
        </button>
      </div>
      <div class="modal-body">
        <div class="help-section">
          <h4>文法书写约定</h4>
          <ul>
            <li>每行一个非终结符的产生式，使用 <code>-&gt;</code> 或 <code>→</code> 分隔左右部，候选以 <code>|</code> 分隔。</li>
            <li>符号之间使用<strong>空格</strong>分隔（如 <code>E -&gt; E + T | T</code>）；第一条产生式左部默认为开始符号。</li>
            <li>空产生式右部使用单个 <code>ε</code> 表示；<code>#</code> 为系统保留结束标记，禁止写入文法，也无需在待分析串末尾手动添加。</li>
            <li>待分析串默认按空格分隔终结符（如 <code>id + id * id</code>）；当文法全部终结符均为单字符时支持紧凑输入（如 <code>cdd</code>）。</li>
          </ul>
        </div>
        <div class="help-section">
          <h4>三态结果说明</h4>
          <ul>
            <li><span class="badge badge-ok">accepted</span> 分析成功并接受当前输入串。</li>
            <li><span class="badge badge-err">rejected</span> 分析正常完成，但输入串不符合当前文法。</li>
            <li><span class="badge badge-warn">inconclusive</span> 文法存在冲突、左递归/结构不满足前提或触发资源上限，无法进行确定性分析。</li>
          </ul>
        </div>
        <div class="help-section">
          <h4>文件导入与快捷键</h4>
          <ul>
            <li>支持导入 UTF-8 纯文本文件（<code>.txt</code> / <code>.cfg</code> / <code>.grammar</code> / <code>.bnf</code>，上限 100 KB）。</li>
            <li>在文法编辑器或输入串框中按 <code>Ctrl + Enter</code>（macOS 为 <code>Cmd + Enter</code>）可立即触发分析。</li>
          </ul>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.modal-backdrop {
  position: fixed;
  inset: 0;
  z-index: 50;
  background: rgba(15, 17, 23, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
}

.modal-card {
  width: min(560px, 100%);
  max-height: 85vh;
  overflow: auto;
  background: var(--bg-surface);
  border: 1px solid var(--border-strong);
  border-radius: var(--radius-lg);
}

.modal-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 16px;
  background: var(--bg-subtle);
  border-bottom: 1px solid var(--border-subtle);
  font-size: 14px;
}

.icon-close {
  border: none;
  background: transparent;
  cursor: pointer;
  color: var(--text-muted);
  display: inline-flex;
  padding: 4px;
  border-radius: var(--radius-sm);
}

.icon-close:hover {
  background: var(--bg-hover);
  color: var(--text-primary);
}

.modal-body {
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.help-section h4 {
  margin: 0 0 6px;
  font-size: 13px;
  color: var(--text-primary);
}

.help-section ul {
  margin: 0;
  padding-left: 18px;
  display: flex;
  flex-direction: column;
  gap: 6px;
  color: var(--text-secondary);
}

.help-section code {
  font-family: var(--font-mono);
  font-size: 12px;
  padding: 1px 5px;
  border-radius: var(--radius-sm);
  background: var(--bg-code);
  border: 1px solid var(--border-subtle);
}
</style>
