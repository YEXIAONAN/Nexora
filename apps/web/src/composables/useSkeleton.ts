import { onBeforeUnmount, ref, watch, type Ref } from 'vue'

/**
 * Delays the skeleton until a request is actually slow, so fast responses
 * never flash a placeholder. When the request completes the skeleton hides
 * immediately and the real content fades in through the page transition.
 */
export function useSkeleton(loading: Ref<boolean>, delay = 160): Ref<boolean> {
  const visible = ref(false)
  let timer: number | undefined

  function clear(): void {
    if (timer !== undefined) {
      window.clearTimeout(timer)
      timer = undefined
    }
  }

  watch(
    loading,
    (value) => {
      clear()
      if (value) {
        timer = window.setTimeout(() => {
          visible.value = true
        }, delay)
      } else {
        visible.value = false
      }
    },
    { immediate: true },
  )

  onBeforeUnmount(clear)

  return visible
}
