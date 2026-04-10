import { request } from './http'

export function createCard(payload) {
  return request('/cards', {
    method: 'POST',
    body: JSON.stringify(payload),
  })
}

export function getCards() {
  return request('/cards')
}

export function getCard(id) {
  return request(`/cards/${id}`)
}