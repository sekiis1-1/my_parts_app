// src/composables/useAutoResize.js
const resizeTextarea = (el) => {
  if (!el || el.tagName !== 'TEXTAREA') return;
  el.style.height = 'auto';
  el.style.height = `${el.scrollHeight}px`;
};

export const vAutoResize = {
  mounted(el) {
    resizeTextarea(el);
    el._onInput = () => resizeTextarea(el);
    el.addEventListener('input', el._onInput);
  },
  updated(el) {
    resizeTextarea(el);
  },
  unmounted(el) {
    if (el._onInput) {
      el.removeEventListener('input', el._onInput);
    }
  }
};