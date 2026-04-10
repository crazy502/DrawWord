import { request } from './http'

export function getNextReview() {
  return request('/reviews/next')
}

export function getReviewAnswer(id) {
  return request(`/reviews/${id}/answer`)
}

export function gradeReview(id, rating) {
  return request(`/reviews/${id}/grade`, {
    method: 'POST',
    body: JSON.stringify({ rating }),
  })
}