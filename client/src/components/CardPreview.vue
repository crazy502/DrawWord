<template>
  <article class="panel card-item">
    <div class="panel-body card-content">
      <div class="card-image-wrap">
        <img class="card-image" :src="imageSrc" :alt="`${card.word} 的联想图`" />
      </div>
      <div class="card-meta">
        <h3 class="card-word">{{ card.word }}</h3>
        <p class="card-detail">创建时间：{{ formatDateTime(card.createdAt) }}</p>
        <p class="card-detail">下次复习：{{ card.nextReview }}</p>
        <p class="card-detail">当前间隔：{{ card.interval }} 天</p>
      </div>
    </div>
  </article>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  card: {
    type: Object,
    required: true,
  },
})

const imageSrc = computed(() => `data:image/png;base64,${props.card.imageData}`)

function formatDateTime(value) {
  return new Date(value).toLocaleString('zh-CN', {
    hour12: false,
  })
}
</script>

<style scoped>
.card-item {
  overflow: hidden;
}

.card-content {
  display: grid;
  gap: 16px;
}

.card-image-wrap {
  border-radius: 18px;
  overflow: hidden;
  border: 1px solid #e2e8f0;
  background: #fff;
}

.card-image {
  width: 100%;
  aspect-ratio: 16 / 9;
  object-fit: contain;
  background:
    linear-gradient(45deg, #f8fafc 25%, transparent 25%),
    linear-gradient(-45deg, #f8fafc 25%, transparent 25%),
    linear-gradient(45deg, transparent 75%, #f8fafc 75%),
    linear-gradient(-45deg, transparent 75%, #f8fafc 75%);
  background-size: 18px 18px;
  background-position: 0 0, 0 9px, 9px -9px, -9px 0;
}

.card-word {
  margin: 0 0 10px;
  font-size: 22px;
}

.card-detail {
  margin: 6px 0 0;
  color: #4b5563;
}
</style>