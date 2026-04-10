<template>
  <section class="panel empty-state">
    <div class="panel-body">
      <h2 class="empty-title">{{ title }}</h2>
      <p class="empty-description">{{ description }}</p>
      <RouterLink v-if="linkTo && linkText" class="empty-link" :to="linkTo">
        {{ linkText }}
      </RouterLink>
    </div>
  </section>
</template>

<script setup>
import { RouterLink } from 'vue-router'

defineProps({
  title: {
    type: String,
    required: true,
  },
  description: {
    type: String,
    required: true,
  },
  linkTo: {
    type: String,
    default: '',
  },
  linkText: {
    type: String,
    default: '',
  },
})
</script>

<style scoped>
.empty-state {
  text-align: center;
}

.empty-title {
  margin: 0;
  font-size: 24px;
}

.empty-description {
  margin: 10px 0 0;
  color: #64748b;
}
</style>