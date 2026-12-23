import { computed, getCurrentScope, onScopeDispose, shallowRef, watch, type Ref } from 'vue'
import type { Trace, TraceStep } from '../types/api'

export type PlaybackSpeed = 1200 | 700 | 350 | 180

export const PLAYBACK_SPEED_OPTIONS: ReadonlyArray<{ value: PlaybackSpeed; label: string }> = [
  { value: 1200, label: '0.5×' },
  { value: 700, label: '1×' },
  { value: 350, label: '2×' },
  { value: 180, label: '4×' },
]

export interface UsePlaybackOptions {
  trace: Readonly<Ref<Trace | undefined>>
  disabled: Readonly<Ref<boolean>>
}

/**
 * 语法分析轨迹逐步回放状态机。
 * 当轨迹替换、结果过期/禁用或宿主作用域销毁时自动停止定时器并清理状态。
 */
export function usePlayback(options: UsePlaybackOptions) {
  const currentIndex = shallowRef(0)
  const isPlaying = shallowRef(false)
  const speedMs = shallowRef<PlaybackSpeed>(700)

  let timer: ReturnType<typeof setInterval> | null = null

  const steps = computed<TraceStep[]>(() => options.trace.value?.steps ?? [])
  const totalSteps = computed(() => steps.value.length)
  const hasSteps = computed(() => totalSteps.value > 0)

  const currentStep = computed<TraceStep | null>(() => {
    if (!hasSteps.value) return null
    const clamped = Math.min(Math.max(0, currentIndex.value), totalSteps.value - 1)
    return steps.value[clamped] ?? null
  })

  const canStepPrev = computed(() => !options.disabled.value && hasSteps.value && currentIndex.value > 0)
  const canStepNext = computed(
    () => !options.disabled.value && hasSteps.value && currentIndex.value < totalSteps.value - 1,
  )

  function stopTimer() {
    if (timer !== null) {
      clearInterval(timer)
      timer = null
    }
    isPlaying.value = false
  }

  function startTimer() {
    stopTimer()
    if (options.disabled.value || !hasSteps.value) return
    if (currentIndex.value >= totalSteps.value - 1) {
      currentIndex.value = 0
    }
    isPlaying.value = true
    timer = setInterval(() => {
      if (options.disabled.value || !hasSteps.value) {
        stopTimer()
        return
      }
      if (currentIndex.value < totalSteps.value - 1) {
        currentIndex.value += 1
      } else {
        stopTimer()
      }
    }, speedMs.value)
  }

  function togglePlay() {
    if (options.disabled.value || !hasSteps.value) return
    if (isPlaying.value) {
      stopTimer()
    } else {
      startTimer()
    }
  }

  function first() {
    if (options.disabled.value || !hasSteps.value) return
    stopTimer()
    currentIndex.value = 0
  }

  function prev() {
    if (!canStepPrev.value) return
    stopTimer()
    currentIndex.value -= 1
  }

  function next() {
    if (!canStepNext.value) return
    stopTimer()
    currentIndex.value += 1
  }

  function last() {
    if (options.disabled.value || !hasSteps.value) return
    stopTimer()
    currentIndex.value = totalSteps.value - 1
  }

  function jumpTo(index: number) {
    if (options.disabled.value || !hasSteps.value) return
    stopTimer()
    currentIndex.value = Math.min(Math.max(0, Math.trunc(index)), totalSteps.value - 1)
  }

  function setSpeed(nextSpeed: PlaybackSpeed) {
    speedMs.value = nextSpeed
    if (isPlaying.value) {
      startTimer()
    }
  }

  // 轨迹切换时重置回放到第一步并停止旧定时任务
  watch(
    () => options.trace.value,
    () => {
      stopTimer()
      currentIndex.value = 0
    },
  )

  // 结果过期或不可交互时立即停止自动播放
  watch(
    () => options.disabled.value,
    (isDisabled) => {
      if (isDisabled) {
        stopTimer()
      }
    },
  )

  if (getCurrentScope()) {
    onScopeDispose(() => {
      stopTimer()
    })
  }

  return {
    currentIndex,
    isPlaying,
    speedMs,
    steps,
    totalSteps,
    hasSteps,
    currentStep,
    canStepPrev,
    canStepNext,
    first,
    prev,
    next,
    last,
    jumpTo,
    togglePlay,
    pause: stopTimer,
    setSpeed,
  }
}
