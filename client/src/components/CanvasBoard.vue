<template>
  <div class="canvas-shell panel">
    <div class="panel-body canvas-body">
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
import { onMounted, ref } from 'vue'

const emit = defineEmits(['stroke-change'])

const canvasRef = ref(null)
const canvasWidth = 720
const canvasHeight = 420
const strokeCount = ref(0)

let isDrawing = false
let activePointerId = null

onMounted(() => {
  resetCanvas()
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
  strokeCount.value = 0
  emit('stroke-change', strokeCount.value)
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
  strokeCount.value += 1
  emit('stroke-change', strokeCount.value)
}

function handlePointerMove(event) {
  if (!isDrawing || activePointerId !== event.pointerId) {
    return
  }

  const { context } = getContext()
  const point = getCanvasPoint(event)

  event.preventDefault()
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

  isDrawing = false
  activePointerId = null
}

function clear() {
  resetCanvas()
}

function exportImage() {
  return canvasRef.value?.toDataURL('image/png') || ''
}

defineExpose({
  clear,
  exportImage,
})
</script>

<style scoped>
.canvas-shell {
  overflow: hidden;
}

.canvas-body {
  padding: 18px;
}

.canvas-board {
  width: 100%;
  display: block;
  border-radius: 18px;
  border: 1px solid #cbd5e1;
  background:
    linear-gradient(0deg, rgba(226, 232, 240, 0.95) 1px, transparent 1px),
    linear-gradient(90deg, rgba(226, 232, 240, 0.95) 1px, transparent 1px),
    #ffffff;
  background-size: 24px 24px;
  touch-action: none;
}
</style>