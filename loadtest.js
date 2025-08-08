// loadtest.js
import http from 'k6/http'
import { sleep } from 'k6'

export default function () {
  http.get('http://localhost:3000')
  sleep(0.1) // 10 RPS 相当に調整
}
