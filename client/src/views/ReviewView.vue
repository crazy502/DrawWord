<template>
  <section>
    <header class="page-header">
      <h2 class="page-title">复习页</h2>
      <p class="page-subtitle">
        先看你自己画的图，再回忆单词。确认答案后，用三档自评更新下一次复习时间。
      </p>
    </header>

    <div v-if="isLoading" class="panel">
      <div class="panel-body">
        <p class="status-text">正在加载待复习卡片...</p>
      </div>
    </div>

    <div v-else-if="!item">
      <EmptyState
        title="今天没有待复习的卡片"
        description="你可以先去学习页创建新单词，系统会从明天开始安排第一次复习。"
        link-to="/learn"
        link-text="去学习页添加单词"
      />
    </div>

    <div v-else class="grid-layout two-columns">
      <section class="panel review-panel">
        <div class="panel-body">
          <div class="review-header">
            <div>
              <span class="review-chip">待复习 {{ dueCount }} 张</span>
            </div>
            <button class="button button-ghost" type="button" @click="loadReview" :disabled="isLoading || isGrading">
              刷新
            </button>
          </div>

          <div class="review-image-wrap">
            <img class="review-image" :src="imageSrc" alt="复习图像" />
          </div>

          <div class="button-row review-actions">
            <button class="button button-primary" type="button" @click="handleShowAnswer" :disabled="answerVisible || isAnswerLoading">
              {{ isAnswerLoading ? '显示中...' : '显示答案' }}
            </button>
          </div>

          <div v-if="answerVisible" class="answer-panel">
            <p class="answer-label">答案</p>
            <h3 class="answer-word">{{ answerWord }}</h3>
            <div class="button-row">
              <button class="button button-success" type="button" :disabled="isGrading" @click="handleGrade('known')">
                认识
              </button>
              <button class="button button-warning" type="button" :disabled="isGrading" @click="handleGrade('vague')">
                模糊
              </button>
              <button class="button button-danger" type="button" :disabled="isGrading" @click="handleGrade('unknown')">
                不认识
              </button>
            </div>
          </div>

          <p v-if="errorMessage" class="status-text error">{{ errorMessage }}</p>
          <p v-if="successMessage" class="status-text success">{{ successMessage }}</p>
        </div>
      </section>

      <aside class="panel">
        <div class="panel-body">
          <h3 class="side-title">复习提示</h3>
          <ul class="info-list">
            <li>
              <span class="info-label">认识</span>
              <strong>拉开间隔</strong>
            </li>
            <li>
              <span class="info-label">模糊</span>
              <strong>很快再复习</strong>
            </li>
            <li>
              <span class="info-label">不认识</span>
              <strong>明天再看</strong>
            </li>
            <li>
              <span class="info-label">节奏</span>
              <strong>先回忆，再评分</strong>
            </li>
          </ul>
        </div>
      </aside>
    </div>
  </section>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import EmptyState from '../components/EmptyState.vue'
import { getNextReview, getReviewAnswer, gradeReview } from '../api/reviews'

const item = ref(null)
const dueCount = ref(0)
const isLoading = ref(false)
const isAnswerLoading = ref(false)
const isGrading = ref(false)
const answerVisible = ref(false)
const answerWord = ref('')
const errorMessage = ref('')
const successMessage = ref('')

const imageSrc = computed(() => {
  if (!item.value) {
    return ''
  }
  return `data:image/png;base64,${item.value.imageData}`
})

async function loadReview() {
  isLoading.value = true
  errorMessage.value = ''
  answerVisible.value = false
  answerWord.value = ''

  try {
    const response = await getNextReview()
    item.value = response.item
    dueCount.value = response.dueCount
  } catch (error) {
    errorMessage.value = error.message || '加载复习内容失败'
  } finally {
    isLoading.value = false
  }
}

async function handleShowAnswer() {
  if (!item.value || answerVisible.value) {
    return
  }

  isAnswerLoading.value = true
  errorMessage.value = ''

  try {
    const response = await getReviewAnswer(item.value.id)
    answerWord.value = response.word
    answerVisible.value = true
  } catch (error) {
    errorMessage.value = error.message || '获取答案失败'
  } finally {
    isAnswerLoading.value = false
  }
}

async function handleGrade(rating) {
  if (!item.value) {
    return
  }

  isGrading.value = true
  errorMessage.value = ''

  try {
    const response = await gradeReview(item.value.id, rating)
    successMessage.value = buildReviewResultMessage(rating, response.nextReview)
    await loadReview()
  } catch (error) {
    errorMessage.value = error.message || '提交复习结果失败'
  } finally {
    isGrading.value = false
  }
}

function ratingText(rating) {
  const map = {
    known: '已掌握',
    vague: '还需要巩固',
    unknown: '刚开始学习',
  }
  return map[rating] || rating
}

function buildReviewResultMessage(rating, nextReview) {
  return `${ratingText(rating)} · ${reviewMomentText(rating, nextReview)}`
}

function reviewMomentText(rating, nextReview) {
  const relativeTime = formatRelativeReviewTime(nextReview)

  if (rating === 'known') {
    return `${relativeTime}再见`
  }

  if (rating === 'unknown') {
    return `${relativeTime}再看`
  }

  return `${relativeTime}复习`
}

function formatRelativeReviewTime(nextReview) {
  const targetDate = parseLocalDate(nextReview)
  if (!targetDate) {
    return '之后'
  }

  const today = startOfDay(new Date())
  const diffDays = Math.round((targetDate.getTime() - today.getTime()) / 86400000)

  if (diffDays <= 0) {
    return '今天'
  }
  if (diffDays === 1) {
    return '明天'
  }
  if (diffDays === 2) {
    return '后天'
  }
  if (diffDays >= 7 && diffDays <= 9) {
    return '下周'
  }

  return `${diffDays}天后`
}

function parseLocalDate(value) {
  if (!value) {
    return null
  }

  const parts = value.split('-').map(Number)
  if (parts.length !== 3 || parts.some(Number.isNaN)) {
    return null
  }

  return new Date(parts[0], parts[1] - 1, parts[2])
}

function startOfDay(date) {
  return new Date(date.getFullYear(), date.getMonth(), date.getDate())
}

onMounted(() => {
  loadReview()
})
</script>

<style scoped>
.review-panel {
  overflow: hidden;
}

.review-header {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  align-items: center;
}

.review-chip {
  display: inline-block;
  padding: 8px 12px;
  border-radius: 999px;
  font-size: 13px;
  font-weight: 700;
  color: #0f766e;
  background: rgba(15, 118, 110, 0.12);
}

.review-image-wrap {
  margin-top: 18px;
  border-radius: 20px;
  overflow: hidden;
  border: 1px solid #e2e8f0;
  background: #fff;
}

.review-image {
  width: 100%;
  aspect-ratio: 16 / 10;
  object-fit: contain;
  background:
    linear-gradient(45deg, #f8fafc 25%, transparent 25%),
    linear-gradient(-45deg, #f8fafc 25%, transparent 25%),
    linear-gradient(45deg, transparent 75%, #f8fafc 75%),
    linear-gradient(-45deg, transparent 75%, #f8fafc 75%);
  background-size: 20px 20px;
  background-position: 0 0, 0 10px, 10px -10px, -10px 0;
}

.review-actions {
  margin-top: 18px;
}

.answer-panel {
  margin-top: 18px;
  padding: 20px;
  border-radius: 20px;
  background: #f8fafc;
  border: 1px solid #dbeafe;
}

.answer-label {
  margin: 0;
  color: #64748b;
  font-size: 14px;
}

.answer-word {
  margin: 8px 0 18px;
  font-size: 30px;
}

.side-title {
  margin: 0 0 16px;
  font-size: 22px;
}
</style>
