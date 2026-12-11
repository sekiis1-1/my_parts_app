// composables/useFocus.js
export const vFocus = {
  mounted(el, binding) {
    if (binding.value === false) return;
    const input = el.tagName === 'INPUT' ? el : el.querySelector('input');
    if (input) {
      input.focus();
    } else {
      el.focus();
    }
  }
};