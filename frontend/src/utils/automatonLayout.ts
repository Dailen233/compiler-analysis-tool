import type { LR0Result, LR0Transition } from '../types/api'

export interface AutomatonNode {
  id: number
  layer: number
  order: number
  x: number
  y: number
  width: number
  height: number
  isInitial: boolean
  isAccept: boolean
  hasConflict: boolean
  itemCount: number
  previewLines: string[]
}

export interface AutomatonEdge {
  id: string
  from: number
  to: number
  symbols: string[]
  label: string
  isSelfLoop: boolean
  isBackward: boolean
  path: string
  labelX: number
  labelY: number
  transitions: LR0Transition[]
}

export interface AutomatonGraph {
  nodes: AutomatonNode[]
  edges: AutomatonEdge[]
  width: number
  height: number
  isLargeGraph: boolean
  tooLargeToRender: boolean
}

export const AUTOMATON_LARGE_THRESHOLD = 40
export const AUTOMATON_HARD_LIMIT = 120

const NODE_WIDTH = 164
const BASE_NODE_HEIGHT = 48
const ITEM_LINE_HEIGHT = 15
const MAX_PREVIEW_ITEMS = 4
const LAYER_GAP_X = 250
const NODE_GAP_Y = 34
const PADDING_X = 88
const PADDING_Y = 72

function formatCompactItem(result: LR0Result, prodIdx: number, dot: number): string {
  const prod = result.productions[prodIdx]
  if (!prod) return '?'
  const before = prod.right.slice(0, dot).join(' ')
  const after = prod.right.slice(dot).join(' ')
  const rhs = `${before}${before ? ' ' : ''}·${after ? ' ' : ''}${after}`.trim()
  return `${prod.left} → ${rhs}`
}

/**
 * 基于后端真实 LR(0) states 与 transitions 计算确定性的分层有向图布局。
 * 正确处理自环、回边、双向循环边与平行边分组。
 */
export function buildAutomatonGraph(result: LR0Result): AutomatonGraph {
  const stateCount = result.states.length
  if (stateCount === 0) {
    return {
      nodes: [],
      edges: [],
      width: 600,
      height: 360,
      isLargeGraph: false,
      tooLargeToRender: false,
    }
  }

  const isLargeGraph = stateCount > AUTOMATON_LARGE_THRESHOLD
  const tooLargeToRender = stateCount > AUTOMATON_HARD_LIMIT

  // 1. 统计每个状态的冲突与接受属性
  const conflictStates = new Set<number>()
  for (const [stateKey, row] of Object.entries(result.action)) {
    for (const acts of Object.values(row)) {
      if (acts.length > 1) {
        conflictStates.add(Number(stateKey))
        break
      }
    }
  }

  const acceptStates = new Set<number>()
  result.states.forEach((items, stateId) => {
    for (const it of items) {
      const prod = result.productions[it.production]
      if (it.production === 0 && prod && it.dot === prod.right.length) {
        acceptStates.add(stateId)
        break
      }
    }
  })

  // 2. BFS 分层（从 I0 出发计算最短路径深度）
  const adj = new Map<number, number[]>()
  const parents = new Map<number, number[]>()
  for (let i = 0; i < stateCount; i++) {
    adj.set(i, [])
    parents.set(i, [])
  }
  for (const tr of result.transitions) {
    if (tr.from !== tr.to) {
      adj.get(tr.from)?.push(tr.to)
      parents.get(tr.to)?.push(tr.from)
    }
  }

  const layerByState = new Map<number, number>([[0, 0]])
  const queue: number[] = [0]
  while (queue.length > 0) {
    const u = queue.shift()!
    const uLayer = layerByState.get(u) ?? 0
    for (const v of adj.get(u) ?? []) {
      if (!layerByState.has(v)) {
        layerByState.set(v, uLayer + 1)
        queue.push(v)
      }
    }
  }
  // 不可达兜底（理论上 LR(0) 规范族全部可达）
  let maxLayer = 0
  for (const l of layerByState.values()) {
    if (l > maxLayer) maxLayer = l
  }
  for (let i = 0; i < stateCount; i++) {
    if (!layerByState.has(i)) {
      layerByState.set(i, maxLayer + 1)
    }
  }

  const layers = new Map<number, number[]>()
  for (let i = 0; i < stateCount; i++) {
    const l = layerByState.get(i) ?? 0
    const bucket = layers.get(l) ?? []
    bucket.push(i)
    layers.set(l, bucket)
  }

  // 3. 按前驱重心对同层节点排序，减少边交叉
  const layerKeys = [...layers.keys()].sort((a, b) => a - b)
  const orderIndex = new Map<number, number>()
  for (const l of layerKeys) {
    const bucket = layers.get(l)!
    if (l > 0) {
      bucket.sort((a, b) => {
        const score = (id: number) => {
          const ps = (parents.get(id) ?? []).filter((p) => (layerByState.get(p) ?? 0) < l)
          if (ps.length === 0) return id
          const sum = ps.reduce((acc, p) => acc + (orderIndex.get(p) ?? p), 0)
          return sum / ps.length
        }
        const diff = score(a) - score(b)
        return diff !== 0 ? diff : a - b
      })
    }
    bucket.forEach((id, idx) => orderIndex.set(id, idx))
  }

  // 4. 计算节点尺寸与坐标
  const nodeHeights = new Map<number, number>()
  const previewByState = new Map<number, string[]>()
  for (let i = 0; i < stateCount; i++) {
    const items = result.states[i]
    const shown = items.slice(0, MAX_PREVIEW_ITEMS).map((it) => formatCompactItem(result, it.production, it.dot))
    if (items.length > MAX_PREVIEW_ITEMS) {
      shown.push(`+${items.length - MAX_PREVIEW_ITEMS} 项...`)
    }
    previewByState.set(i, shown)
    nodeHeights.set(i, BASE_NODE_HEIGHT + shown.length * ITEM_LINE_HEIGHT)
  }

  const layerTotalHeights = new Map<number, number>()
  let maxLayerHeight = 0
  for (const l of layerKeys) {
    const bucket = layers.get(l)!
    const totalH =
      bucket.reduce((sum, id) => sum + (nodeHeights.get(id) ?? BASE_NODE_HEIGHT), 0) +
      Math.max(0, bucket.length - 1) * NODE_GAP_Y
    layerTotalHeights.set(l, totalH)
    if (totalH > maxLayerHeight) maxLayerHeight = totalH
  }

  const nodes: AutomatonNode[] = []
  const nodeMap = new Map<number, AutomatonNode>()

  for (const l of layerKeys) {
    const bucket = layers.get(l)!
    const totalH = layerTotalHeights.get(l) ?? 0
    let cursorY = PADDING_Y + (maxLayerHeight - totalH) / 2
    const x = PADDING_X + l * LAYER_GAP_X

    bucket.forEach((stateId, order) => {
      const h = nodeHeights.get(stateId) ?? BASE_NODE_HEIGHT
      const node: AutomatonNode = {
        id: stateId,
        layer: l,
        order,
        x,
        y: cursorY,
        width: NODE_WIDTH,
        height: h,
        isInitial: stateId === 0,
        isAccept: acceptStates.has(stateId),
        hasConflict: conflictStates.has(stateId),
        itemCount: result.states[stateId].length,
        previewLines: previewByState.get(stateId) ?? [],
      }
      nodes.push(node)
      nodeMap.set(stateId, node)
      cursorY += h + NODE_GAP_Y
    })
  }
  nodes.sort((a, b) => a.id - b.id)

  // 5. 按 (from, to) 合并平行边并生成优雅的无重叠贝塞尔曲线
  const edgeGroups = new Map<string, LR0Transition[]>()
  for (const tr of result.transitions) {
    const key = `${tr.from}->${tr.to}`
    const list = edgeGroups.get(key) ?? []
    list.push(tr)
    edgeGroups.set(key, list)
  }

  const edges: AutomatonEdge[] = []
  for (const [key, list] of edgeGroups.entries()) {
    const from = list[0].from
    const to = list[0].to
    const src = nodeMap.get(from)
    const dst = nodeMap.get(to)
    if (!src || !dst) continue

    const symbols = list.map((t) => t.symbol)
    const label = symbols.join(', ')
    const isSelfLoop = from === to
    const isBackward = dst.layer <= src.layer && !isSelfLoop
    const hasReverse = !isSelfLoop && edgeGroups.has(`${to}->${from}`)

    let path: string
    let labelX: number
    let labelY: number

    if (isSelfLoop) {
      // 节点顶部对称自环弧线
      const startX = src.x + src.width * 0.32
      const endX = src.x + src.width * 0.68
      const topY = src.y
      const loopHeight = 46
      path = `M ${startX} ${topY} C ${startX - 18} ${topY - loopHeight}, ${endX + 18} ${topY - loopHeight}, ${endX} ${topY}`
      labelX = src.x + src.width / 2
      labelY = topY - loopHeight + 8
    } else if (src.layer === dst.layer) {
      // 同层节点连线：沿节点外侧弧线绕行，彻底避免竖直穿越中间节点
      const orderDist = Math.abs(src.order - dst.order)
      const goingDown = dst.y > src.y
      if (orderDist === 1) {
        // 相邻同层节点直接短连线（微偏移区分双向）
        const xOffset = goingDown ? -12 : 12
        const sx = src.x + src.width / 2 + (hasReverse ? xOffset : 0)
        const sy = goingDown ? src.y + src.height : src.y
        const tx = dst.x + dst.width / 2 + (hasReverse ? xOffset : 0)
        const ty = goingDown ? dst.y : dst.y + dst.height
        const midY = (sy + ty) / 2
        const bend = hasReverse ? (goingDown ? -18 : 18) : 0
        path = `M ${sx} ${sy} Q ${sx + bend} ${midY}, ${tx} ${ty}`
        labelX = sx + bend * 0.7 + (goingDown ? -14 : 14)
        labelY = midY
      } else {
        // 跨越中间节点的同层长弧：向上走左侧外绕，向下走右侧外绕，绝不穿模
        const useLeft = !goingDown
        const sx = useLeft ? src.x : src.x + src.width
        const sy = src.y + src.height * (useLeft ? 0.68 : 0.32)
        const tx = useLeft ? dst.x : dst.x + dst.width
        const ty = dst.y + dst.height * (useLeft ? 0.32 : 0.68)
        const arcSpan = 42 + orderDist * 22
        const ctrlX = useLeft ? sx - arcSpan : sx + arcSpan
        path = `M ${sx} ${sy} C ${ctrlX} ${sy}, ${ctrlX} ${ty}, ${tx} ${ty}`
        labelX = useLeft ? ctrlX + 6 : ctrlX - 6
        labelY = (sy + ty) / 2
      }
    } else if (isBackward) {
      // 跨层回边：从底部优雅弧线绕回前层
      const sx = src.x + src.width / 2
      const sy = src.y + src.height
      const tx = dst.x + dst.width / 2
      const ty = dst.y + dst.height
      const span = Math.abs(src.x - dst.x)
      const curveDrop = Math.min(120, 48 + span * 0.14)
      const ctrlY = Math.max(sy, ty) + curveDrop
      path = `M ${sx} ${sy} C ${sx} ${ctrlY}, ${tx} ${ctrlY}, ${tx} ${ty}`
      labelX = (sx + tx) / 2
      labelY = ctrlY - 8
    } else {
      // 正向边（含跨层或双向边偏移）
      const sx = src.x + src.width
      const sy = src.y + src.height / 2 + (hasReverse ? -10 : 0)
      const tx = dst.x
      const ty = dst.y + dst.height / 2 + (hasReverse ? -10 : 0)
      const dx = Math.max(48, (tx - sx) * 0.45)
      const archOffset = dst.layer - src.layer > 1 ? -28 : hasReverse ? -16 : 0
      const c1x = sx + dx
      const c1y = sy + archOffset
      const c2x = tx - dx
      const c2y = ty + archOffset
      path = `M ${sx} ${sy} C ${c1x} ${c1y}, ${c2x} ${c2y}, ${tx} ${ty}`
      labelX = (sx + c1x + c2x + tx) / 4
      labelY = (sy + c1y + c2y + ty) / 4 - 8
    }

    edges.push({
      id: key,
      from,
      to,
      symbols,
      label,
      isSelfLoop,
      isBackward,
      path,
      labelX,
      labelY,
      transitions: list,
    })
  }

  const width = Math.max(640, PADDING_X * 2 + (layerKeys.length - 1) * LAYER_GAP_X + NODE_WIDTH)
  const height = Math.max(380, PADDING_Y * 2 + maxLayerHeight + 90)

  return {
    nodes,
    edges,
    width,
    height,
    isLargeGraph,
    tooLargeToRender,
  }
}
