import { createRouter, createWebHistory } from 'vue-router'
import LearnView from '../views/LearnView.vue'
import ReviewView from '../views/ReviewView.vue'
import CardListView from '../views/CardListView.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      redirect: '/learn',
    },
    {
      path: '/learn',
      name: 'learn',
      component: LearnView,
    },
    {
      path: '/review',
      name: 'review',
      component: ReviewView,
    },
    {
      path: '/cards',
      name: 'cards',
      component: CardListView,
    },
  ],
})

export default router