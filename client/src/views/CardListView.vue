<template>
  <section>
    <header class="page-header">
      <h2 class="page-title">单词列表</h2>
      <p class="page-subtitle">这里展示所有已经保存的单词和对应图像，先保持简单查看，不加复杂预览弹窗。</p>
    </header>

    <div class="button-row list-toolbar">
      <button class="button button-ghost" type="button" @click="loadCards" :disabled="isLoading">
        {{ isLoading ? '加载中...' : '刷新列表' }}
      </button>
    </div>

    <p v-if="errorMessage" class="status-text error">{{ errorMessage }}</p>

    <div v-if="isLoading" class="panel">
      <div class="panel-body">
        <p class="status-text">正在加载单词列表...</p>
      </div>
    </div>

    <div v-else-if="cards.length === 0">
      <EmptyState
        title="还没有保存任何单词"
        description="先去学习页输入单词并画图，保存后这里会显示你的卡片。"
        link-to="/learn"
        link-text="去学习页"
      />
    </div>

    <div v-else class="card-grid">
      <CardPreview v-for="card in cards" :key="card.id" :card="card" />
    </div>
  </section>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { getCards } from '../api/cards'
import CardPreview from '../components/CardPreview.vue'
import EmptyState from '../components/EmptyState.vue'

const cards = ref([])
const isLoading = ref(false)
const errorMessage = ref('')

async function loadCards() {
  isLoading.value = true
  errorMessage.value = ''

  try {
    const response = await getCards()
    cards.value = response.items || []
  } catch (error) {
    errorMessage.value = error.message || '加载单词列表失败'
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  loadCards()
})
</script>

<style scoped>
.list-toolbar {
  margin-bottom: 18px;
}
</style>