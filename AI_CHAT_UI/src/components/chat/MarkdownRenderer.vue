<script setup lang="ts">
import { onMounted, onUnmounted, ref, watch } from 'vue'
import MarkdownIt from 'markdown-it'
// #ifdef H5
import hljs from 'highlight.js'
// #endif
import { copyText } from '@/utils/platform'

const props = withDefaults(defineProps<{
  content: string
  streaming?: boolean
}>(), {
  streaming: false,
})

const markdown = new MarkdownIt({
  html: false,
  linkify: true,
  typographer: true,
  breaks: true,
})

const defaultLinkOpen = markdown.renderer.rules.link_open
markdown.renderer.rules.link_open = (tokens, index, options, env, self) => {
  tokens[index].attrSet('target', '_blank')
  tokens[index].attrSet('rel', 'noopener noreferrer nofollow')
  if (defaultLinkOpen) return defaultLinkOpen(tokens, index, options, env, self)
  return self.renderToken(tokens, index, options)
}

const keywords = new Set([
  'async', 'await', 'break', 'case', 'catch', 'class', 'const', 'continue', 'def', 'default',
  'else', 'export', 'extends', 'finally', 'for', 'from', 'function', 'if', 'import', 'in',
  'interface', 'let', 'new', 'of', 'package', 'private', 'public', 'return', 'static', 'switch',
  'this', 'throw', 'try', 'type', 'var', 'void', 'while', 'yield',
])
const literals = new Set(['true', 'false', 'null', 'undefined', 'None', 'True', 'False'])

/** Lightweight syntax coloring for rich-text platforms that cannot run highlight.js. */
function highlightMiniCode(code: string) {
  let result = ''
  let index = 0
  const plain = (value: string) => markdown.utils.escapeHtml(value)
  const colored = (value: string, color: string) =>
    `<span style="color:${color}">${plain(value)}</span>`

  while (index < code.length) {
    const char = code[index]
    const next = code[index + 1]
    if ((char === '/' && next === '/') || char === '#') {
      const end = code.indexOf('\n', index)
      const stop = end === -1 ? code.length : end
      result += colored(code.slice(index, stop), '#7d8799')
      index = stop
    } else if (char === '/' && next === '*') {
      const end = code.indexOf('*/', index + 2)
      const stop = end === -1 ? code.length : end + 2
      result += colored(code.slice(index, stop), '#7d8799')
      index = stop
    } else if (char === '"' || char === "'" || char === '`') {
      let stop = index + 1
      while (stop < code.length) {
        if (code[stop] === char && code[stop - 1] !== '\\') {
          stop += 1
          break
        }
        stop += 1
      }
      result += colored(code.slice(index, stop), '#a5d6a7')
      index = stop
    } else if (/[A-Za-z_$]/.test(char)) {
      let stop = index + 1
      while (stop < code.length && /[\w$]/.test(code[stop])) stop += 1
      const word = code.slice(index, stop)
      if (keywords.has(word)) result += colored(word, '#c792ea')
      else if (literals.has(word)) result += colored(word, '#f78c6c')
      else result += plain(word)
      index = stop
    } else if (/\d/.test(char)) {
      let stop = index + 1
      while (stop < code.length && /[\d.xa-fA-F]/.test(code[stop])) stop += 1
      result += colored(code.slice(index, stop), '#f78c6c')
      index = stop
    } else {
      result += plain(char)
      index += 1
    }
  }
  return result
}

function highlightCode(code: string, language: string) {
  let highlighted = ''
  // #ifdef H5
  highlighted = language && hljs.getLanguage(language)
    ? hljs.highlight(code, { language }).value
    : markdown.utils.escapeHtml(code)
  // #endif
  // #ifndef H5
  highlighted = highlightMiniCode(code)
  // #endif
  return highlighted
}

markdown.renderer.rules.table_open = () =>
  '<div class="table-scroll" style="display:block;max-width:100%;margin:14px 0;overflow-x:auto"><table>'
markdown.renderer.rules.table_close = () => '</table></div>'
markdown.renderer.rules.hr = () => '<div class="markdown-divider"></div>\n'

markdown.renderer.rules.fence = (tokens, index) => {
  const token = tokens[index]
  const rawLanguage = (token.info || '').trim().split(/\s+/)[0]
  const language = rawLanguage.replace(/[^\w+#-]/g, '') || 'text'
  let copyButton = ''
  // #ifdef H5
  copyButton = `<button type="button" class="code-copy" aria-label="复制代码" data-code="${encodeURIComponent(token.content)}">复制代码</button>`
  // #endif
  return `<div class="code-block" style="max-width:100%;margin:16px 0;border:1px solid #283243;border-radius:12px;overflow:hidden;background:#111827">`
    + `<div class="code-header" style="display:flex;align-items:center;justify-content:space-between;min-height:36px;box-sizing:border-box;padding:5px 10px 5px 14px;border-bottom:1px solid #283243;background:#182233;color:#9aa7ba;font-size:11px;line-height:1.5">`
    + `<span>${markdown.utils.escapeHtml(rawLanguage || 'text')}</span>${copyButton}</div>`
    + `<pre style="max-width:100%;margin:0;padding:16px;overflow:auto;background:#111827"><code class="hljs language-${language}" style="display:block;min-width:max-content;color:#dce5f2;font-family:Consolas,Monaco,'Courier New',monospace;font-size:12.5px;line-height:1.7;white-space:pre;tab-size:4">${highlightCode(token.content, rawLanguage)}</code></pre></div>`
}

const allowedTags = new Set([
  'a', 'blockquote', 'br', 'button', 'code', 'del', 'div', 'em', 'h1', 'h2', 'h3', 'h4',
  'h5', 'h6', 'hr', 'li', 'ol', 'p', 'pre', 'span', 'strong', 'table', 'tbody', 'td',
  'th', 'thead', 'tr', 'ul',
])
const globalAttributes = new Set(['class', 'style'])

function safeAttribute(tag: string, name: string, value: string) {
  if (globalAttributes.has(name) || (tag === 'button' && ['data-code', 'aria-label'].includes(name)) || name === 'type') {
    if (name === 'style' && /url|expression|javascript|behavior/i.test(value)) return ''
    return `${name}="${value.replace(/"/g, '&quot;')}"`
  }
  if (tag === 'a' && ['href', 'target', 'rel'].includes(name)) {
    if (name === 'href' && !/^(https?:|mailto:|tel:|#|\/)/i.test(value)) return ''
    return `${name}="${value.replace(/"/g, '&quot;')}"`
  }
  return ''
}

/** Rebuild tags from an allowlist instead of merely removing known-dangerous markup. */
function sanitizeHtml(html: string) {
  return html.replace(/<!--[\s\S]*?-->/g, '').replace(/<\/?([a-zA-Z][\w-]*)([^>]*)>/g, (source, rawTag: string, rawAttributes: string) => {
    const tag = rawTag.toLowerCase()
    if (!allowedTags.has(tag)) return ''
    if (source.startsWith('</')) return `</${tag}>`
    const attributes: string[] = []
    const pattern = /([a-zA-Z][\w:-]*)\s*=\s*(?:"([^"]*)"|'([^']*)')/g
    let match: RegExpExecArray | null
    while ((match = pattern.exec(rawAttributes))) {
      const attribute = safeAttribute(tag, match[1].toLowerCase(), match[2] ?? match[3] ?? '')
      if (attribute) attributes.push(attribute)
    }
    const suffix = tag === 'br' || tag === 'hr' ? ' /' : ''
    return `<${tag}${attributes.length ? ` ${attributes.join(' ')}` : ''}${suffix}>`
  })
}

const renderedHtml = ref('')
const STREAM_RENDER_INTERVAL = 1000 / 30
let renderTimer: ReturnType<typeof setTimeout> | undefined
let lastRenderAt = 0

function clearRenderTimer() {
  if (renderTimer === undefined) return
  clearTimeout(renderTimer)
  renderTimer = undefined
}

function renderNow() {
  clearRenderTimer()
  lastRenderAt = Date.now()
  renderedHtml.value = sanitizeHtml(markdown.render(props.content || ''))
}

function scheduleStreamRender() {
  if (renderTimer !== undefined) return
  const delay = Math.max(0, STREAM_RENDER_INTERVAL - (Date.now() - lastRenderAt))
  if (delay === 0) {
    renderNow()
    return
  }
  renderTimer = setTimeout(renderNow, delay)
}

watch(
  [() => props.content, () => props.streaming],
  ([, streaming]) => {
    if (streaming) scheduleStreamRender()
    else renderNow()
  },
)

renderNow()
onUnmounted(clearRenderTimer)

// #ifdef H5
const markdownBody = ref<HTMLElement | { $el?: HTMLElement } | null>(null)
let nativeClickTarget: HTMLElement | null = null

function handleContentClick(event: Event) {
  const button = event.composedPath().find((target): target is HTMLElement =>
    target instanceof HTMLElement && target.classList.contains('code-copy'),
  )
  if (!button) return
  const encoded = button.getAttribute('data-code')
  if (!encoded) return
  try {
    void copyText(decodeURIComponent(encoded), '代码已复制')
  } catch {
    void copyText(encoded, '代码已复制')
  }
}

onMounted(() => {
  const target = markdownBody.value
  nativeClickTarget = target instanceof HTMLElement ? target : target?.$el ?? null
  nativeClickTarget?.addEventListener('click', handleContentClick)
})

onUnmounted(() => {
  nativeClickTarget?.removeEventListener('click', handleContentClick)
  nativeClickTarget = null
})
// #endif
</script>

<template>
  <view class="markdown-renderer">
    <!-- #ifdef H5 -->
    <view ref="markdownBody" class="markdown-body" v-html="renderedHtml" />
    <!-- #endif -->
    <!-- #ifndef H5 -->
    <rich-text class="markdown-body" :nodes="renderedHtml" />
    <!-- #endif -->
    <text v-if="streaming" class="streaming-cursor" aria-label="正在生成" />
  </view>
</template>

<style scoped lang="scss">
.markdown-renderer {
  min-width: 0;
  max-width: 100%;
  color: var(--color-text);
  font-size: 15px;
  line-height: 1.75;
  overflow-wrap: anywhere;
  word-break: break-word;

  :deep(.markdown-body) {
    min-width: 0;
    max-width: 100%;

    > p:first-child,
    > h1:first-child,
    > h2:first-child,
    > h3:first-child,
    > h4:first-child,
    > h5:first-child,
    > h6:first-child,
    > ul:first-child,
    > ol:first-child,
    > blockquote:first-child { margin-top: 0; }
    > p:last-child,
    > ul:last-child,
    > ol:last-child,
    > blockquote:last-child { margin-bottom: 0; }
    p { margin: 10px 0; line-height: inherit; }
    strong { color: var(--color-text); font-weight: 600; }
    h1, h2, h3, h4, h5, h6 {
      margin: 24px 0 10px;
      color: var(--color-text);
      font-weight: 600;
      line-height: 1.4;
      letter-spacing: -0.2px;
    }
    h1 { padding-bottom: 8px; border-bottom: 1px solid var(--color-border); font-size: 23px; }
    h2 { font-size: 20px; }
    h3 { font-size: 17px; }
    h4 { font-size: 16px; }
    h5, h6 { font-size: 15px; }
    ul, ol { margin: 10px 0; padding-left: 24px; }
    ul { list-style: disc; }
    ol { list-style: decimal; }
    li { margin: 4px 0; padding-left: 2px; line-height: 1.7; }
    li::marker { color: var(--color-text-tertiary); }
    li > ul, li > ol { margin: 4px 0; }
    a { color: var(--color-primary); text-decoration: underline; text-decoration-color: var(--color-primary-border); text-underline-offset: 3px; }
    blockquote {
      margin: 14px 0;
      padding: 8px 14px;
      border-left: 3px solid var(--color-primary-border);
      border-radius: 0 var(--radius-sm) var(--radius-sm) 0;
      color: var(--color-text-secondary);
      background: var(--color-surface-muted);
    }
    blockquote > p:first-child { margin-top: 0; }
    blockquote > p:last-child { margin-bottom: 0; }
    :not(pre) > code {
      padding: 2px 5px;
      border: 1px solid var(--color-border);
      border-radius: var(--radius-sm);
      color: #334155;
      font-family: Consolas, Monaco, 'Courier New', monospace;
      font-size: 0.88em;
      overflow-wrap: anywhere;
      background: var(--color-surface-muted);
    }
    .table-scroll { border: 1px solid var(--color-border); border-radius: var(--radius-md); }
    table { width: 100%; min-width: 440px; margin: 0; border-collapse: collapse; font-size: 13px; line-height: 1.6; }
    th, td { padding: 9px 12px; border-right: 1px solid var(--color-border); border-bottom: 1px solid var(--color-border); text-align: left; vertical-align: top; }
    th { color: var(--color-text-secondary); font-weight: 550; white-space: nowrap; background: var(--color-surface-muted); }
    tr:last-child td { border-bottom: 0; }
    th:last-child, td:last-child { border-right: 0; }
    .markdown-divider { height: 0; margin: 22px 0; border-top: 1px solid var(--color-border); }
    del { color: var(--color-text-tertiary); }
    .code-header > span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
    .code-copy {
      flex: none;
      min-height: 26px;
      margin: 0 0 0 12px;
      padding: 0 8px;
      border: 1px solid #364154;
      border-radius: 6px;
      color: #c1ccdc;
      font-size: 10px;
      line-height: 24px;
      cursor: pointer;
      background: #202b3c;
      &::after { border: 0; }
    }
  }

  :deep(.hljs-comment),
  :deep(.hljs-quote) { color: #7d8799; font-style: italic; }
  :deep(.hljs-keyword),
  :deep(.hljs-selector-tag),
  :deep(.hljs-template-tag),
  :deep(.hljs-type) { color: #c792ea; }
  :deep(.hljs-string),
  :deep(.hljs-regexp),
  :deep(.hljs-addition) { color: #a5d6a7; }
  :deep(.hljs-number),
  :deep(.hljs-literal),
  :deep(.hljs-symbol),
  :deep(.hljs-meta) { color: #f78c6c; }
  :deep(.hljs-title),
  :deep(.hljs-title.function_),
  :deep(.hljs-section) { color: #82aaff; }
  :deep(.hljs-title.class_),
  :deep(.hljs-attribute),
  :deep(.hljs-attr),
  :deep(.hljs-variable),
  :deep(.hljs-template-variable) { color: #ffcb6b; }
  :deep(.hljs-built_in),
  :deep(.hljs-name),
  :deep(.hljs-selector-id),
  :deep(.hljs-selector-class) { color: #89ddff; }
  :deep(.hljs-deletion) { color: #f07178; }
}

.streaming-cursor {
  display: inline-block;
  width: 2px;
  height: 1.1em;
  margin-left: 4px;
  vertical-align: -0.16em;
  border-radius: 2px;
  background: var(--color-primary);
  animation: cursor-blink 1s var(--ease-standard) infinite;
}

/* #ifdef H5 */
.markdown-renderer :deep(.code-copy:hover) { border-color: #52617a; color: #fff; background: #2a374b; }
/* #endif */

@keyframes cursor-blink {
  0%, 100% { opacity: 0.35; }
  50% { opacity: 1; }
}

@media (prefers-reduced-motion: reduce) {
  .streaming-cursor { animation: none; opacity: 1; }
}

@media screen and (max-width: 767px) {
  .markdown-renderer { font-size: 14px; line-height: 1.75; }
  .markdown-renderer :deep(.markdown-body) {
    h1, h2, h3, h4, h5, h6 { margin: 20px 0 9px; letter-spacing: -0.1px; }
    h1 { padding-bottom: 7px; font-size: 21px; }
    h2 { font-size: 18px; }
    h3, h4 { font-size: 16px; }
    h5, h6 { font-size: 14px; }
    ul, ol { padding-left: 21px; }
    blockquote { margin: 12px 0; padding: 7px 11px; }
    table { min-width: 360px; font-size: 12px; }
    th, td { padding: 8px 10px; }
    pre { padding: 13px !important; }
    pre > code { font-size: 12px !important; line-height: 1.65 !important; }
  }
}

@media screen and (max-width: 360px) {
  .markdown-renderer :deep(.markdown-body) {
    table { min-width: 320px; }
    th, td { padding: 7px 9px; }
  }
}
</style>
