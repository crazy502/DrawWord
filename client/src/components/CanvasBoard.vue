<template>
  <div class="canvas-shell">
    <div class="canvas-toolbar">
      <div class="canvas-actions">
        <button
          class="button button-ghost canvas-action"
          type="button"
          :disabled="!canUndo"
          :title="undoTitle"
          @click="undo"
        >
          撤回
        </button>
        <button
          class="button button-ghost canvas-action"
          type="button"
          :disabled="!canRedo"
          :title="redoTitle"
          @click="redo"
        >
          重做
        </button>
        <button
          class="button button-secondary canvas-action"
          type="button"
          :disabled="isEmpty"
          :title="clearTitle"
          @click="clear"
        >
          清空
        </button>
      </div>
      <div class="canvas-meta" :class="{ 'is-empty': isEmpty }">
        <span class="canvas-meta-label">有效笔画</span>
        <strong class="canvas-meta-value">{{ strokeCount }}</strong>
      </div>
    </div>

    <div class="canvas-stage">
      <canvas
        ref="canvasRef"
        class="canvas-board"
        :width="canvasWidth"
        :height="canvasHeight"
        @pointerdown="handlePointerDown"
        @pointermove="handlePointerMove"
        @pointerup="handlePointerUp"
        @pointerleave="handlePointerUp"
        @pointercancel="handlePointerUp"
      />
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'

const emit = defineEmits(['state-change'])

const canvasRef = ref(null)
const canvasWidth = 720
const canvasHeight = 420
const strokes = ref([])
const redoStack = ref([])

const strokeCount = computed(() => strokes.value.length)
const isEmpty = computed(() => strokeCount.value === 0)
const canUndo = computed(() => strokeCount.value > 0)
const canRedo = computed(() => redoStack.value.length > 0)
const undoTitle = computed(() => (canUndo.value ? '撤回上一笔' : '当前没有可撤回内容'))
const redoTitle = computed(() => (canRedo.value ? '恢复刚刚撤回的笔画' : '当前没有可重做内容'))
const clearTitle = computed(() => (isEmpty.value ? '当前画板为空' : '清空当前画板'))

let isDrawing = false
let activePointerId = null
let currentStroke = []

onMounted(() => {
  resetCanvas()
  emitState()
})

function getContext() {
  const canvas = canvasRef.value
  const context = canvas?.getContext('2d')

  if (!canvas || !context) {
    throw new Error('Canvas is not ready')
  }

  return { canvas, context }
}

function setupBrush(context) {
  context.lineCap = 'round'
  context.lineJoin = 'round'
  context.lineWidth = 6
  context.strokeStyle = '#111827'
  context.fillStyle = '#111827'
}

function resetCanvas() {
  const { canvas, context } = getContext()
  context.clearRect(0, 0, canvas.width, canvas.height)
  context.fillStyle = '#ffffff'
  context.fillRect(0, 0, canvas.width, canvas.height)
  setupBrush(context)
}

function emitState() {
  emit('state-change', {
    strokeCount: strokeCount.value,
    isEmpty: isEmpty.value,
    canUndo: canUndo.value,
    canRedo: canRedo.value,
  })
}

function getCanvasPoint(event) {
  const canvas = canvasRef.value
  const rect = canvas.getBoundingClientRect()
  const scaleX = canvas.width / rect.width
  const scaleY = canvas.height / rect.height

  return {
    x: (event.clientX - rect.left) * scaleX,
    y: (event.clientY - rect.top) * scaleY,
  }
}

function drawDot(context, point) {
  context.beginPath()
  context.arc(point.x, point.y, 2.5, 0, Math.PI * 2)
  context.fill()
}

function drawStroke(context, stroke) {
  if (!stroke || stroke.length === 0) {
    return
  }

  setupBrush(context)
  if (stroke.length === 1) {
    drawDot(context, stroke[0])
    return
  }

  context.beginPath()
  context.moveTo(stroke[0].x, stroke[0].y)

  for (let index = 1; index < stroke.length; index += 1) {
    const point = stroke[index]
    context.lineTo(point.x, point.y)
  }

  context.stroke()
  context.closePath()
}

function redrawCanvas() {
  resetCanvas()

  const { context } = getContext()
  for (const stroke of strokes.value) {
    drawStroke(context, stroke)
  }
}

function handlePointerDown(event) {
  if (event.button !== undefined && event.button !== 0) {
    return
  }

  const { canvas, context } = getContext()
  const point = getCanvasPoint(event)

  event.preventDefault()
  canvas.setPointerCapture?.(event.pointerId)
  setupBrush(context)
  drawDot(context, point)
  context.beginPath()
  context.moveTo(point.x, point.y)

  isDrawing = true
  activePointerId = event.pointerId
  currentStroke = [point]
}

function handlePointerMove(event) {
  if (!isDrawing || activePointerId !== event.pointerId) {
    return
  }

  const { context } = getContext()
  const point = getCanvasPoint(event)

  event.preventDefault()
  currentStroke.push(point)
  context.lineTo(point.x, point.y)
  context.stroke()
}

function handlePointerUp(event) {
  if (!isDrawing) {
    return
  }
  if (activePointerId !== null && activePointerId !== event.pointerId) {
    return
  }

  const { context } = getContext()
  context.closePath()

  if (currentStroke.length > 0) {
    strokes.value.push([...currentStroke])
    redoStack.value = []
    emitState()
  }

  currentStroke = []
  isDrawing = false
  activePointerId = null
}

function undo() {
  if (!canUndo.value || isDrawing) {
    return
  }

  const stroke = strokes.value.pop()
  if (!stroke) {
    return
  }

  redoStack.value.push(stroke)
  redrawCanvas()
  emitState()
}

function redo() {
  if (!canRedo.value || isDrawing) {
    return
  }

  const stroke = redoStack.value.pop()
  if (!stroke) {
    return
  }

  strokes.value.push(stroke)
  redrawCanvas()
  emitState()
}

function clear() {
  if (isDrawing) {
    isDrawing = false
    activePointerId = null
    currentStroke = []
  }

  strokes.value = []
  redoStack.value = []
  resetCanvas()
  emitState()
}

function exportImage() {
  return canvasRef.value?.toDataURL('image/png') || ''
}

function getStrokeCount() {
  return strokeCount.value
}

defineExpose({
  undo,
  redo,
  clear,
  exportImage,
  getStrokeCount,
})
</script>

<style scoped>
.canvas-shell {
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-width: 0;
}

.canvas-toolbar {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: 10px;
  align-items: center;
}

.canvas-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.canvas-action {
  min-width: 78px;
}

.canvas-meta {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  border-radius: 999px;
  border: 1px solid #e2e8f0;
  background: #f8fafc;
  color: #475569;
  font-size: 13px;
  font-weight: 700;
}

.canvas-meta-label {
  white-space: nowrap;
}

.canvas-meta-value {
  color: #0f172a;
  font-size: 14px;
}

.canvas-meta.is-empty .canvas-meta-value {
  color: #64748b;
}

.canvas-stage {
  display: flex;
  justify-content: center;
  align-items: center;
  padding: 10px;
  border: 1px solid #dbe3eb;
  border-radius: 14px;
  background: #ffffff;
}

.canvas-board {
  display: block;
  width: min(100%, calc(clamp(300px, 48vh, 500px) * 1.7142857));
  max-width: 100%;
  height: auto;
  aspect-ratio: 12 / 7;
  border-radius: 12px;
  border: 1px solid #cbd5e1;
  background:
    linear-gradient(0deg, rgba(226, 232, 240, 0.95) 1px, transparent 1px),
    linear-gradient(90deg, rgba(226, 232, 240, 0.95) 1px, transparent 1px),
    #ffffff;
  background-size: 24px 24px;
  touch-action: none;
}

@media (max-width: 720px) {
  .canvas-meta {
    width: 100%;
    justify-content: space-between;
  }

  .canvas-board {
    width: 100%;
  }
}
</style>
