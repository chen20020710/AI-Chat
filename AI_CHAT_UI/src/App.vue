<script lang="ts">
export default {
  name: 'App',
}
</script>

<style lang="scss">
:root,
page {
  --color-primary: #5965e8;
  --color-primary-hover: #4854d5;
  --color-primary-active: #3c47ba;
  --color-primary-light: #eef0ff;
  --color-primary-border: #dfe3ff;
  --color-accent: #0f9f8f;
  --color-text: #182033;
  --color-text-secondary: #5d687a;
  --color-text-tertiary: #8b95a7;
  --color-text-inverse: #ffffff;
  --color-border: #e7eaf0;
  --color-border-strong: #d8dee8;
  --color-background: #f5f7fb;
  --color-surface: #ffffff;
  --color-surface-muted: #f8f9fc;
  --color-sidebar: #f8f9fb;
  --color-user-bubble: #edf1ff;
  --color-success: #16866b;
  --color-success-light: #eaf8f3;
  --color-warning: #bd7614;
  --color-warning-light: #fff6e7;
  --color-danger: #d94b60;
  --color-danger-light: #fff0f2;
  --shadow-xs: 0 1px 2px rgba(24, 32, 51, 0.04);
  --shadow-sm: 0 4px 14px rgba(24, 32, 51, 0.06);
  --shadow-card: 0 10px 32px rgba(24, 32, 51, 0.07);
  --shadow-popover: 0 18px 48px rgba(24, 32, 51, 0.14);
  --radius-sm: 8px;
  --radius-md: 12px;
  --radius-lg: 16px;
  --radius-xl: 22px;
  --radius-round: 999px;
  --duration-fast: 160ms;
  --duration-normal: 240ms;
  --ease-standard: cubic-bezier(0.2, 0, 0, 1);
  min-height: 100%;
  color: var(--color-text);
  background: var(--color-background);
  font-family: Inter, -apple-system, BlinkMacSystemFont, "Segoe UI", "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", sans-serif;
  font-size: 14px;
  line-height: 1.5;
  -webkit-font-smoothing: antialiased;
  text-rendering: optimizeLegibility;
}

view,
text,
scroll-view,
swiper,
image,
textarea,
input,
button,
form,
label,
picker {
  box-sizing: border-box;
}

button {
  padding: 0;
  margin: 0;
  line-height: inherit;
  background: transparent;
  transition: background-color var(--duration-fast) var(--ease-standard),
    border-color var(--duration-fast) var(--ease-standard),
    color var(--duration-fast) var(--ease-standard),
    box-shadow var(--duration-fast) var(--ease-standard),
    transform var(--duration-fast) var(--ease-standard);
}

button::after {
  border: 0;
}

button[disabled] {
  cursor: not-allowed;
}

input,
textarea {
  color: var(--color-text);
}

/* #ifdef H5 */
html,
body,
#app {
  width: 100%;
  height: 100%;
  margin: 0;
}

body {
  overflow: hidden;
}

uni-page-body {
  min-height: 100%;
}

button,
[role='button'] {
  cursor: pointer;
  -webkit-tap-highlight-color: transparent;
}

button:focus-visible,
input:focus-visible,
textarea:focus-visible,
[role='button']:focus-visible {
  outline: 2px solid var(--color-primary);
  outline-offset: 2px;
}

* {
  scrollbar-width: thin;
  scrollbar-color: #cbd2df transparent;
}

*::-webkit-scrollbar {
  width: 6px;
  height: 6px;
}

*::-webkit-scrollbar-thumb {
  border-radius: 999px;
  background: #cbd2df;
}

*::-webkit-scrollbar-track {
  background: transparent;
}

/* Picker popups must render above AdminModal (z-index 1200).
   Actual runtime class names in this uni-app version:
   .uni-picker-container / .uni-picker-custom (not BEM __-suffixed). */
.uni-picker-container,
.uni-picker-custom,
.uni-mask {
  z-index: 2000 !important;
}

/* uni.showModal 的遮罩同样使用 .uni-mask（已被上面的 2000 抬高），
   但对话框本体 .uni-modal 仍是默认 999，会被遮罩覆盖导致「确定/取消」点不动。
   这里把对话框抬到遮罩之上，恢复所有确认类操作（删除会话、工具、智能体、模型等）。 */
.uni-modal {
  z-index: 2001 !important;
}

.uni-picker-container .uni-picker-custom {
  box-sizing: border-box;
  overflow: hidden;
  border: 1px solid var(--color-border);
  border-bottom: 0;
  border-radius: 18px 18px 0 0;
  background: var(--color-surface);
  box-shadow: 0 -16px 48px rgba(24, 32, 51, 0.16);
}

.uni-picker-container .uni-picker-header {
  display: flex;
  box-sizing: border-box;
  height: 58px;
  align-items: center;
  justify-content: space-between;
  padding: 0 14px;
  border-bottom: 1px solid var(--color-border);
  background: var(--color-surface);
  color: var(--color-text);
}

.uni-picker-container .uni-picker-header::after {
  display: none;
}

.uni-picker-container .uni-picker-action {
  display: inline-flex;
  width: auto;
  min-width: 68px;
  max-width: none;
  height: 36px;
  align-items: center;
  justify-content: center;
  margin: 0;
  padding: 0 16px;
  border: 1px solid transparent;
  border-radius: 10px;
  font-size: 14px;
  font-weight: 500;
  line-height: 1;
  white-space: nowrap;
  cursor: pointer;
  transition: border-color var(--duration-fast) var(--ease-standard),
    background-color var(--duration-fast) var(--ease-standard),
    box-shadow var(--duration-fast) var(--ease-standard);
}

.uni-picker-container .uni-picker-action::after {
  border: 0;
}

.uni-picker-container .uni-picker-action.uni-picker-action-cancel {
  float: none;
  border-color: var(--color-border);
  background: var(--color-surface-muted);
  color: var(--color-text-secondary);
}

.uni-picker-container .uni-picker-action.uni-picker-action-confirm {
  float: none;
  background: var(--color-primary);
  box-shadow: 0 4px 12px rgba(89, 101, 232, 0.2);
  color: var(--color-text-inverse);
  font-weight: 600;
}

.uni-picker-container .uni-picker-action.uni-picker-action-cancel:hover {
  border-color: var(--color-primary-border);
  background: var(--color-primary-light);
  color: var(--color-primary);
}

.uni-picker-container .uni-picker-action.uni-picker-action-confirm:hover {
  background: var(--color-primary-hover);
}

.uni-picker-container .uni-picker-content {
  background: var(--color-surface);
}

.uni-picker-container .uni-picker-content .uni-picker-item {
  color: var(--color-text-secondary);
  font-size: 15px;
  letter-spacing: 0.01em;
}

.uni-picker-container .uni-picker-view-indicator {
  border-top: 1px solid var(--color-primary-border);
  border-bottom: 1px solid var(--color-primary-border);
  background: var(--color-primary-light);
}

@media screen and (min-width: 500px) and (min-height: 500px) {
  .uni-picker-container .uni-picker-custom {
    width: 360px;
    max-width: calc(100vw - 32px);
    border-bottom: 1px solid var(--color-border);
    border-radius: 18px;
    box-shadow: 0 24px 70px rgba(24, 32, 51, 0.2);
  }

  .uni-picker-container .uni-picker-header {
    border-radius: 18px 18px 0 0;
  }

  .uni-picker-container .uni-picker-content {
    border-radius: 0 0 18px 18px;
  }

  .uni-picker-container.uni-selector-select .uni-picker-select {
    padding: 8px;
    border-radius: 18px;
    background: var(--color-surface);
  }

  .uni-picker-container.uni-selector-select .uni-picker-item {
    height: 40px;
    margin: 2px 0;
    padding: 0 12px;
    border-radius: 10px;
    color: var(--color-text-secondary);
    font-size: 14px;
    line-height: 40px;
    text-align: left;
    transition: background-color var(--duration-fast) var(--ease-standard),
      color var(--duration-fast) var(--ease-standard);
  }

  .uni-picker-container.uni-selector-select .uni-picker-item:hover {
    background: var(--color-surface-muted);
    color: var(--color-text);
  }

  .uni-picker-container.uni-selector-select .uni-picker-item.selected,
  .uni-picker-container.uni-selector-select .uni-picker-item.selected:hover {
    background: var(--color-primary-light);
    color: var(--color-primary);
    font-weight: 600;
  }
}

@media screen and (max-width: 499px), screen and (max-height: 499px) {
  .uni-picker-container .uni-picker-custom {
    width: 100%;
    max-width: none;
    border-bottom: 0;
    border-radius: 18px 18px 0 0;
  }

  .uni-picker-container .uni-picker-header {
    height: 56px;
    padding: 0 12px;
  }

  .uni-picker-container .uni-picker-action {
    min-width: 64px;
    padding: 0 14px;
  }
}

/* #endif */

@media (prefers-reduced-motion: reduce) {
  *,
  *::before,
  *::after {
    scroll-behavior: auto !important;
    animation-duration: 0.01ms !important;
    animation-iteration-count: 1 !important;
    transition-duration: 0.01ms !important;
  }
}
</style>
