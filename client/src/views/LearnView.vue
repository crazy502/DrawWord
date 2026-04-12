<template>
  <section class="learn-page">
    <header class="page-header learn-header">
      <div>
        <h2 class="page-title learn-title">学习工作区</h2>
        <p class="page-subtitle learn-subtitle">
          先选词，再画图，再保存。页面以当前操作链路为核心组织，尽量让推荐、输入、画板和保存在首屏内保持可见。
        </p>
      </div>
    </header>

    <div class="learn-workspace">
      <aside class="learn-sidebar">
        <section class="panel learn-panel recommend-panel">
          <div class="panel-body">
            <div class="recommend-header">
              <div>
                <h3 class="section-title">今日推荐</h3>
                <p class="section-subtitle">点击推荐词即可填入输入框。</p>
              </div>
              <button class="button button-ghost compact-button" type="button" :disabled="isLoadingRecommendations" @click="loadTodayWords">
                {{ isLoadingRecommendations ? '加载中...' : '换一批' }}
              </button>
            </div>

            <p v-if="recommendationError" class="status-text error">{{ recommendationError }}</p>
            <p v-else-if="isLoadingRecommendations" class="status-text">正在加载推荐单词...</p>
            <p v-else-if="todayWords.length === 0" class="status-text">暂时没有可推荐的新词了。</p>

            <div v-else class="recommend-grid">
              <button
                v-for="item in todayWords"
                :key="item.word"
                class="recommend-word"
                :class="{ 'is-active': isRecommendedActive(item) }"
                :aria-pressed="isRecommendedActive(item)"
                type="button"
                @click="handleSelectRecommendedWord(item)"
              >
                <span class="recommend-word-text">{{ item.word }}</span>
              </button>
            </div>
          </div>
        </section>

        <section class="panel learn-panel input-panel">
          <div class="panel-body">
            <label class="form-label" for="word-input">英文单词</label>
            <input
              id="word-input"
              ref="wordInputRef"
              v-model="word"
              class="text-input"
              type="text"
              autocomplete="off"
              placeholder="例如：apple"
              @input="handleWordInput"
            />
            <p class="helper-text">如果当前画板不为空，切换推荐词会先确认并清空画板，避免词和图不一致。</p>
          </div>
        </section>

        <section class="panel learn-panel status-panel">
          <div class="panel-body">
            <h3 class="section-title">当前状态</h3>
            <ul class="status-list-compact">
              <li class="status-row">
                <span class="status-key">单词输入</span>
                <strong class="status-value">{{ word.trim() ? word.trim() : '尚未输入' }}</strong>
              </li>
              <li class="status-row">
                <span class="status-key">有效笔画</span>
                <strong class="status-value">{{ boardState.strokeCount }} 笔</strong>
              </li>
              <li class="status-row">
                <span class="status-key">保存状态</span>
                <strong class="status-value">{{ saveStatusLabel }}</strong>
              </li>
              <li v-if="lastSavedWord" class="status-row">
                <span class="status-key">最近保存</span>
                <strong class="status-value status-value-subtle">{{ lastSavedWord }}</strong>
              </li>
            </ul>
          </div>
        </section>
      </aside>

      <section class="panel learn-main">
        <div class="panel-body learn-main-body">
          <div class="learn-main-head">
            <div>
              <h3 class="section-title">画板操作区</h3>
              <p class="section-subtitle">一次按下到抬起算一笔。支持撤回、重做和清空。</p>
            </div>
          </div>

          <div class="learn-canvas-wrap">
            <CanvasBoard ref="canvasRef" @state-change="handleBoardStateChange" />
          </div>

          <div class="learn-action-bar">
            <div class="learn-action-summary">
              <span class="learn-action-label">当前待保存单词</span>
              <strong class="learn-action-word">{{ word.trim() ? word.trim() : '未填写' }}</strong>
              <span class="learn-action-hint">{{ actionHint }}</span>
            </div>
            <button class="button button-primary save-button" type="button" :disabled="saveDisabled" @click="handleSave">
              {{ isSaving ? '保存中...' : '保存卡片' }}
            </button>
          </div>

          <div class="learn-feedback">
            <p class="status-text" :class="feedbackState.type">{{ feedbackState.message }}</p>
          </div>
        </div>
      </section>
    </div>
  </section>
</template>

<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { createCard } from '../api/cards'
import { getTodayWords } from '../api/wordbooks'
import CanvasBoard from '../components/CanvasBoard.vue'

const recommendationCount = 5
const successFeedbackDuration = 3000

const canvasRef = ref(null)
const wordInputRef = ref(null)
const word = ref('')
const todayWords = ref([])
const selectedRecommendedWord = ref('')
const boardState = ref({
  strokeCount: 0,
  isEmpty: true,
  canUndo: false,
  canRedo: false,
})
const isLoadingRecommendations = ref(false)
const isSaving = ref(false)
const hasInteracted = ref(false)
const recommendationError = ref('')
const lastSavedWord = ref('')
const transientFeedback = ref(null)
let successFeedbackTimer = null

const saveDisabled = computed(() => {
  return !word.value.trim() || boardState.value.isEmpty || isSaving.value
})

const saveStatusLabel = computed(() => {
  if (isSaving.value) {
    return '保存中'
  }

  if (!word.value.trim() && boardState.value.isEmpty) {
    return '等待输入和绘制'
  }

  if (!word.value.trim()) {
    return '等待输入单词'
  }

  if (boardState.value.isEmpty) {
    return '等待至少一笔绘制'
  }

  return '可以保存'
})

const actionHint = computed(() => {
  if (isSaving.value) {
    return '正在保存当前卡片'
  }

  if (!word.value.trim() && boardState.value.isEmpty) {
    return '先输入单词并画至少一笔'
  }

  if (!word.value.trim()) {
    return '先输入英文单词'
  }

  if (boardState.value.isEmpty) {
    return '再画至少一笔即可保存'
  }

  return '可以直接保存当前卡片'
})

const feedbackState = computed(() => {
  if (transientFeedback.value) {
    return transientFeedback.value
  }

  if (!hasInteracted.value) {
    return {
      type: 'info',
      message: '输入单词并完成至少一笔绘制后即可保存。',
    }
  }

  if (!word.value.trim() && boardState.value.isEmpty) {
    return {
      type: 'info',
      message: '请输入英文单词，并完成至少一笔绘制。',
    }
  }

  if (!word.value.trim()) {
    return {
      type: 'info',
      message: '请先输入英文单词。',
    }
  }

  if (boardState.value.isEmpty) {
    return {
      type: 'info',
      message: '请先在画板上完成至少一笔绘制。',
    }
  }

  return {
    type: 'info',
    message: '当前条件已满足，可以保存卡片。',
  }
})

function handleBoardStateChange(state) {
  boardState.value = state
}

function normalizeWord(value) {
  return value.trim().toLowerCase()
}

function focusWordInput() {
  nextTick(() => {
    wordInputRef.value?.focus()
  })
}

function isRecommendedActive(item) {
  const selected = normalizeWord(selectedRecommendedWord.value)
  if (!selected) {
    return false
  }

  return selected === normalizeWord(item.word) && selected === normalizeWord(word.value)
}

async function loadTodayWords() {
  isLoadingRecommendations.value = true
  recommendationError.value = ''

  try {
    const response = await getTodayWords(recommendationCount)
    todayWords.value = response.words || []
  } catch (error) {
    recommendationError.value = error.message || '加载今日推荐失败'
  } finally {
    isLoadingRecommendations.value = false
  }
}

function handleWordInput() {
  hasInteracted.value = true
  clearTransientFeedback()

  if (selectedRecommendedWord.value && normalizeWord(word.value) !== normalizeWord(selectedRecommendedWord.value)) {
    selectedRecommendedWord.value = ''
  }
}

function handleSelectRecommendedWord(item) {
  if (!boardState.value.isEmpty) {
    const confirmed = window.confirm(`当前画板已有内容，切换到“${item.word}”会清空画板。是否继续？`)
    if (!confirmed) {
      return
    }
    canvasRef.value?.clear()
  }

  hasInteracted.value = true
  clearTransientFeedback()
  selectedRecommendedWord.value = item.word
  word.value = item.word
  focusWordInput()
}

async function handleSave() {
  if (saveDisabled.value) {
    hasInteracted.value = true
    return
  }

  isSaving.value = true
  clearTransientFeedback()

  try {
    const dataUrl = canvasRef.value?.exportImage() || ''
    const imageData = dataUrl.split(',')[1] || ''

    const response = await createCard({
      word: word.value.trim(),
      imageData,
      strokeCount: boardState.value.strokeCount,
    })

    lastSavedWord.value = response.word
    selectedRecommendedWord.value = ''
    word.value = ''
    canvasRef.value?.clear()
    await loadTodayWords()
    setTransientFeedback('success', `已保存单词：${response.word}`, successFeedbackDuration)
    focusWordInput()
  } catch (error) {
    setTransientFeedback('error', error.message || '保存失败，请稍后重试')
  } finally {
    isSaving.value = false
  }
}

function setTransientFeedback(type, message, autoClearMs = 0) {
  clearSuccessFeedbackTimer()
  transientFeedback.value = { type, message }

  if (autoClearMs > 0) {
    successFeedbackTimer = window.setTimeout(() => {
      transientFeedback.value = null
      successFeedbackTimer = null
    }, autoClearMs)
  }
}

function clearTransientFeedback() {
  clearSuccessFeedbackTimer()
  transientFeedback.value = null
}

function clearSuccessFeedbackTimer() {
  if (successFeedbackTimer !== null) {
    window.clearTimeout(successFeedbackTimer)
    successFeedbackTimer = null
  }
}

watch(
  () => boardState.value.strokeCount,
  (nextValue, previousValue) => {
    if (nextValue === previousValue) {
      return
    }

    hasInteracted.value = true
    clearTransientFeedback()
  },
)

onMounted(() => {
  loadTodayWords()
  focusWordInput()
})

onBeforeUnmount(() => {
  clearSuccessFeedbackTimer()
})
</script>

<style scoped>
.learn-header {
  margin-bottom: 14px;
}

.learn-title {
  font-size: 26px;
}

.learn-subtitle {
  max-width: 860px;
  font-size: 14px;
}

.learn-workspace {
  display: grid;
  grid-template-columns: minmax(280px, 340px) minmax(0, 1fr);
  gap: 16px;
  align-items: start;
}

.learn-sidebar {
  display: grid;
  gap: 12px;
  align-content: start;
  min-width: 0;
}

.learn-main {
  min-width: 0;
}

.learn-panel :deep(.panel-body) {
  padding: 14px 16px;
}

.learn-main-body {
  display: flex;
  flex-direction: column;
  gap: 14px;
  padding: 16px 18px;
}

.learn-main-head {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  align-items: flex-start;
}

.section-title {
  margin: 0;
  font-size: 18px;
}

.section-subtitle {
  margin: 4px 0 0;
  color: #64748b;
  font-size: 13px;
}

.recommend-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 12px;
}

.compact-button {
  white-space: nowrap;
}

.recommend-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px;
  margin-top: 12px;
  max-height: 190px;
  overflow-y: auto;
}

.recommend-word {
  padding: 12px;
  border-radius: 14px;
  border: 1px solid #d8e2ec;
  background: #f8fbff;
  text-align: left;
}

.recommend-word.is-active {
  border-color: #2563eb;
  background: #eff6ff;
  box-shadow: inset 0 0 0 1px rgba(37, 99, 235, 0.12);
}

.recommend-word-text {
  display: block;
  color: #0f172a;
  font-size: 15px;
  font-weight: 700;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.status-list-compact {
  list-style: none;
  margin: 12px 0 0;
  padding: 0;
  display: grid;
  gap: 8px;
}

.status-row {
  display: grid;
  grid-template-columns: 88px minmax(0, 1fr);
  gap: 12px;
  align-items: start;
  padding: 8px 0;
  border-bottom: 1px solid #eef2f7;
}

.status-row:last-child {
  border-bottom: none;
  padding-bottom: 0;
}

.status-key {
  color: #64748b;
  font-size: 13px;
}

.status-value {
  min-width: 0;
  color: #0f172a;
  font-size: 14px;
  word-break: break-word;
}

.status-value-subtle {
  color: #475569;
  font-size: 13px;
  font-weight: 600;
}

.learn-canvas-wrap {
  min-width: 0;
}

.learn-action-bar {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  padding-top: 12px;
  border-top: 1px solid #e5e7eb;
}

.learn-action-summary {
  display: grid;
  gap: 4px;
}

.learn-action-label {
  color: #64748b;
  font-size: 12px;
}

.learn-action-word {
  color: #0f172a;
  font-size: 16px;
}

.learn-action-hint {
  color: #64748b;
  font-size: 13px;
}

.save-button {
  min-width: 140px;
}

.learn-feedback {
  display: grid;
  gap: 8px;
  min-height: 20px;
}

.learn-feedback .status-text {
  padding: 10px 12px;
  border: 1px solid #e2e8f0;
  border-radius: 12px;
  background: #f8fafc;
}

.status-text.info {
  color: #475569;
}

.learn-feedback .status-text.info {
  border-color: #e2e8f0;
  background: #f8fafc;
}

.learn-feedback .status-text.success {
  border-color: #bbf7d0;
  background: #f0fdf4;
}

.learn-feedback .status-text.error {
  border-color: #fecaca;
  background: #fef2f2;
}

@media (max-width: 1023px) {
  .learn-workspace {
    grid-template-columns: 1fr;
  }

  .learn-sidebar {
    order: 0;
  }

  .learn-main {
    order: 1;
  }
}

@media (max-width: 767px) {
  .learn-title {
    font-size: 24px;
  }

  .recommend-grid {
    grid-template-columns: 1fr;
    max-height: 220px;
  }

  .status-row {
    grid-template-columns: 1fr;
    gap: 4px;
  }

  .learn-action-bar {
    align-items: stretch;
  }

  .save-button {
    width: 100%;
  }
}
</style>
