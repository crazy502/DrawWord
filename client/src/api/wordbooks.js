import { request } from './http'

export function getTodayWords(count = 5) {
  return request(`/wordbooks/today?count=${count}`)
}
