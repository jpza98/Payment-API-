import { ref, watch, onMounted } from 'vue'

const STORAGE_KEY = 'payment-dashboard-theme'

function getStored(): boolean {
  if (typeof window === 'undefined') return false
  const v = localStorage.getItem(STORAGE_KEY)
  if (v === 'dark') return true
  if (v === 'light') return false
  return window.matchMedia('(prefers-color-scheme: dark)').matches
}

function apply(isDark: boolean) {
  if (typeof document === 'undefined') return
  const root = document.documentElement
  if (isDark) {
    root.classList.add('dark')
  } else {
    root.classList.remove('dark')
  }
}

export function useDark() {
  const isDark = ref(getStored())
  onMounted(() => apply(isDark.value))
  watch(isDark, (v) => {
    apply(v)
    localStorage.setItem(STORAGE_KEY, v ? 'dark' : 'light')
  })
  function toggle() {
    isDark.value = !isDark.value
  }
  return { isDark, toggle }
}
