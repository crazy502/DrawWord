<template>
  <header class="nav-shell">
    <div class="nav-inner">
      <div>
        <div class="nav-badge">DrawWord</div>
        <h1 class="nav-title">自己画图记单词</h1>
      </div>
      <nav class="nav-links">
        <RouterLink class="nav-link" to="/learn">学习</RouterLink>
        <RouterLink class="nav-link" to="/review">复习</RouterLink>
        <RouterLink class="nav-link" to="/cards">单词列表</RouterLink>
      </nav>
    </div>
  </header>
</template>

<script setup>
import { RouterLink } from 'vue-router'
</script>

<style scoped>
.nav-shell {
  position: sticky;
  top: 0;
  z-index: 20;
  backdrop-filter: blur(14px);
  background: rgba(247, 248, 251, 0.82);
  border-bottom: 1px solid rgba(203, 213, 225, 0.8);
}

.nav-inner {
  width: 100%;
  max-width: 1180px;
  margin: 0 auto;
  padding: 10px 16px;
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  justify-content: space-between;
  align-items: center;
}

.nav-badge {
  display: inline-block;
  padding: 4px 8px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: #0f766e;
  background: rgba(15, 118, 110, 0.12);
}

.nav-title {
  margin: 4px 0 0;
  font-size: 18px;
}

.nav-links {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.nav-link {
  padding: 8px 12px;
  border-radius: 999px;
  color: #334155;
  text-decoration: none;
  font-weight: 600;
  background: rgba(255, 255, 255, 0.8);
  border: 1px solid rgba(226, 232, 240, 0.9);
}

.nav-link.router-link-active {
  color: #fff;
  background: linear-gradient(135deg, #0f766e, #2563eb);
  border-color: transparent;
}

@media (max-width: 767px) {
  .nav-badge {
    display: none;
  }
}
</style>
