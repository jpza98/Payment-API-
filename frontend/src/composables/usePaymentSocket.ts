import { onUnmounted, ref } from 'vue'
import type { Payment } from '../types'

export function usePaymentSocket(getToken: () => string | null, onPayment: (p: Payment) => void) {
  const connected = ref(false)
  const ws = ref<WebSocket | null>(null)
  let reconnectTimer: ReturnType<typeof setTimeout> | null = null

  function connect() {
    const token = getToken()
    if (!token) return
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const host = window.location.host
    const url = `${protocol}//${host}/ws?token=${encodeURIComponent(token)}`
    const socket = new WebSocket(url)
    ws.value = socket

    socket.onopen = () => {
      connected.value = true
    }
    socket.onclose = () => {
      connected.value = false
      ws.value = null
      reconnectTimer = setTimeout(connect, 3000)
    }
    socket.onerror = () => {}
    socket.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data as string)
        if (data.type === 'payment' && data.payload) {
          onPayment(data.payload as Payment)
        }
      } catch {
      }
    }
  }

  function disconnect() {
    if (reconnectTimer) {
      clearTimeout(reconnectTimer)
      reconnectTimer = null
    }
    if (ws.value) {
      ws.value.close()
      ws.value = null
    }
    connected.value = false
  }

  onUnmounted(disconnect)

  return { connected, connect, disconnect }
}
