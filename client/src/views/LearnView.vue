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
                type="button"
                @click="handleSelectRecommendedWord(item)"
              >
                <span class="recommend-word-text">{{ item.word }}</span>
                <span class="recommend-word-meta">{{ item.level }} · drawable {{ item.drawable_score }}</span>
              </button>
            </div>
          </div>
        </section>

        <section class="panel learn-panel input-panel">
          <div class="panel-body">
            <label class="form-label" for="word-input">英文单词</label>
            <input
              id="word-input"
              v-model="word"
              class="text-input"
              type="text"
              autocomplete="off"
              placeholder="例如：apple"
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
                <span class="status-key">保存条件</span>
                <strong class="status-value">输入单词 + 至少一笔</strong>
              </li>
              <li class="status-row">
                <span class="status-key">推荐来源</span>
                <strong class="status-value">本地词书</strong>
              </li>
              <li v-if="lastSavedWord" class="status-row">
                <span class="status-key">最近保存</span>
                <strong class="status-value">{{ lastSavedWord }}</strong>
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
            </div>
            <button class="button button-primary save-button" type="button" :disabled="saveDisabled" @click="handleSave">
              {{ isSaving ? '保存中...' : '保存卡片' }}
            </button>
          </div>

          <div class="learn-feedback">
            <p v-if="errorMessage" class="status-text error">{{ errorMessage }}</p>
            <p v-if="successMessage" class="status-text success">{{ successMessage }}</p>
          </div>
        </div>
      </section>
    </div>
  </section>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { createCard } from '../api/cards'
import { getTodayWords } from '../api/wordbooks'
import CanvasBoard from '../components/CanvasBoard.vue'

const recommendationCount = 5

const canvasRef = ref(null)
const word = ref('')
const todayWords = ref([])
const boardState = ref({
  strokeCount: 0,
  isEmpty: true,
  canUndo: false,
  canRedo: false,
})
const isLoadingRecommendations = ref(false)
const isSaving = ref(false)
const recommendationError = ref('')
const errorMessage = ref('')
const successMessage = ref('')
const lastSavedWord = ref('')

const saveDisabled = computed(() => {
  return !word.value.trim() || boardState.value.isEmpty || isSaving.value
})

function handleBoardStateChange(state) {
  boardState.value = state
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

function handleSelectRecommendedWord(item) {
  if (!boardState.value.isEmpty) {
    const confirmed = window.confirm(`当前画板已有内容，切换到“${item.word}”会清空画板。是否继续？`)
    if (!confirmed) {
      return
    }
    canvasRef.value?.clear()
  }

  word.value = item.word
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
      strokeCount: boardState.value.strokeCount,
    })

    lastSavedWord.value = response.word
    successMessage.value = `已保存单词：${response.word}`
    word.value = ''
    canvasRef.value?.clear()
    await loadTodayWords()
  } catch (error) {
    errorMessage.value = error.message || '保存失败，请稍后重试'
  } finally {
    isSaving.value = false
  }
}

onMounted(() => {
  loadTodayWords()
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

.recommend-word-text {
  display: block;
  color: #0f172a;
  font-size: 15px;
  font-weight: 700;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.recommend-word-meta {
  display: block;
  margin-top: 4px;
  color: #64748b;
  font-size: 12px;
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
  gap: 2px;
}

.learn-action-label {
  color: #64748b;
  font-size: 12px;
}

.learn-action-word {
  color: #0f172a;
  font-size: 16px;
}

.save-button {
  min-width: 140px;
}

.learn-feedback {
  display: grid;
  gap: 8px;
  min-height: 20px;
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
