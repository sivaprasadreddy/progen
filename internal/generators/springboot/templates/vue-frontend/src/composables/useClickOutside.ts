import { watch, type Ref } from 'vue';

/**
 * Invokes `handler` when a mouse click happens outside the referenced element,
 * while `enabled` is true.
 */
export function useClickOutside(
  target: Readonly<Ref<HTMLElement | null>>,
  handler: () => void,
  enabled: Readonly<Ref<boolean>>,
): void {
  const listener = (event: MouseEvent) => {
    if (target.value && !target.value.contains(event.target as Node)) {
      handler();
    }
  };
  watch(
    enabled,
    (on, _previous, onCleanup) => {
      if (!on) {
        return;
      }
      document.addEventListener('click', listener);
      onCleanup(() => document.removeEventListener('click', listener));
    },
    { immediate: true },
  );
}
