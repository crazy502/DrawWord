<template>
  <section>
    <header class="page-header">
      <h2 class="page-title">学习页</h2>
      <p class="page-subtitle">
        输入英文单词，然后把你脑中的联想画出来。只有亲手生成过一次记忆，这张卡片才会被保存。
      </p>
    </header>

    <div class="grid-layout two-columns">
      <div>
        <label class="form-label" for="word-input">英文单词</label>
        <input
          id="word-input"
          v-model="word"
          class="text-input"
          type="text"
          autocomplete="off"
          placeholder="例如：apple"
        />
        <p class="helper-text">必须输入单词，并且至少在画板上绘制一次，保存按钮才会启用。</p>

        <div class="canvas-section">
          <CanvasBoard ref="canvasRef" @stroke-change="handleStrokeChange" />
        </div>

        <div class="button-row action-row">
          <button class="button button-secondary" type="button" @click="handleClear">清空画板</button>
          <button class="button button-primary" type="button" :disabled="saveDisabled" @click="handleSave">
            {{ isSaving ? '保存中...' : '保存卡片' }}
          </button>
        </div>

        <p v-if="errorMessage" class="status-text error">{{ errorMessage }}</p>
        <p v-if="successMessage" class="status-text success">{{ successMessage }}</p>
      </div>

      <aside class="panel">
        <div class="panel-body">
          <h3 class="side-title">当前状态</h3>
          <ul class="info-list">
            <li>
              <span class="info-label">单词输入</span>
              <strong>{{ word.trim() ? word.trim() : '尚未输入' }}</strong>
            </li>
            <li>
              <span class="info-label">绘制次数</span>
              <strong>{{ strokeCount }} 次</strong>
            </li>
            <li>
              <span class="info-label">保存规则</span>
              <strong>输入单词 + 至少一次绘制</strong>
            </li>
            <li v-if="lastSavedWord">
              <span class="info-label">最近保存</span>
              <strong>{{ lastSavedWord }}</strong>
            </li>
          </ul>
        </div>
      </aside>
    </div>
  </section>
</template>

<script setup>
import { computed, ref } from 'vue'
import { createCard } from '../api/cards'
import CanvasBoard from '../components/CanvasBoard.vue'

const canvasRef = ref(null)
const word = ref('')
const strokeCount = ref(0)
const isSaving = ref(false)
const errorMessage = ref('')
const successMessage = ref('')
const lastSavedWord = ref('')

const saveDisabled = computed(() => {
  return !word.value.trim() || strokeCount.value <= 0 || isSaving.value
})

function handleStrokeChange(count) {
  strokeCount.value = count
}

function handleClear() {
  canvasRef.value?.clear()
  errorMessage.value = ''
  successMessage.value = ''
}

async function handleSave() {
  if (saveDisabled.value) {
    return
  }

  isSaving.value = true
  errorMessage.value = ''
  successMessage.value = ''

  try {
    const dataUrl = canvasRef.value?.exportImage() || ''
    const imageData = dataUrl.split(',')[1] || ''

    const response = await createCard({
      word: word.value.trim(),
      imageData,
      strokeCount: strokeCount.value,
    })

    lastSavedWord.value = response.word
    successMessage.value = `已保存单词：${response.word}`
    word.value = ''
    canvasRef.value?.clear()
  } catch (error) {
    errorMessage.value = error.message || '保存失败，请稍后重试'
  } finally {
    isSaving.value = false
  }
}
</script>

<style scoped>
.canvas-section {
  margin-top: 18px;
}

.action-row {
  margin-top: 18px;
}

.side-title {
  margin: 0 0 16px;
  font-size: 22px;
}
</style>