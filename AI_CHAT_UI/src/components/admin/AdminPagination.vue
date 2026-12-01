<template>
  <view class="pagination" aria-label="分页导航">
    <text class="total-label">共 {{ total }} 条</text>
    <text class="mobile-page-label">{{ page }} / {{ totalPages }}</text>
    <view class="page-controls">
      <button
        class="page-button direction-button"
        :disabled="disabled || page <= 1"
        aria-label="上一页"
        @click="changePage(page - 1)"
      >
        <AppIcon name="chevron-left" :size="17" />
        <text>上一页</text>
      </button>
      <view class="page-numbers">
        <template v-for="item in pageItems" :key="item.key">
          <text v-if="item.type === 'ellipsis'" class="page-ellipsis">…</text>
          <button
            v-else
            class="page-button page-number"
            :class="{ active: item.value === page }"
            :disabled="disabled"
            :aria-label="`第 ${item.value} 页`"
            :aria-current="item.value === page ? 'page' : undefined"
            @click="changePage(item.value)"
          >
            {{ item.value }}
          </button>
        </template>
      </view>
      <button
        class="page-button direction-button"
        :disabled="disabled || page >= totalPages"
        aria-label="下一页"
        @click="changePage(page + 1)"
      >
        <text>下一页</text>
        <AppIcon name="chevron-right" :size="17" />
      </button>
    </view>
  </view>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import AppIcon from '@/components/common/AppIcon.vue'

const props = withDefaults(
  defineProps<{
    page: number
    total: number
    pageSize: number
    disabled?: boolean
  }>(),
  { disabled: false },
)
const emit = defineEmits<{
  (event: 'change', page: number): void
}>()

type PageItem =
  | { key: string; type: 'page'; value: number }
  | { key: string; type: 'ellipsis'; value?: never }

const totalPages = computed(() => Math.max(1, Math.ceil(props.total / props.pageSize)))
const pageItems = computed<PageItem[]>(() => {
  const total = totalPages.value
  const current = Math.min(Math.max(1, props.page), total)
  if (total <= 7) {
    return Array.from({ length: total }, (_, index) => ({
      key: `page-${index + 1}`,
      type: 'page' as const,
      value: index + 1,
    }))
  }

  const pages = new Set<number>([1, total, current - 1, current, current + 1])
  const ordered = [...pages].filter((value) => value >= 1 && value <= total).sort((a, b) => a - b)
  const items: PageItem[] = []
  ordered.forEach((value, index) => {
    if (index > 0 && value - ordered[index - 1] > 1) {
      items.push({ key: `ellipsis-${ordered[index - 1]}-${value}`, type: 'ellipsis' })
    }
    items.push({ key: `page-${value}`, type: 'page', value })
  })
  return items
})

function changePage(page: number): void {
  const normalized = Math.min(Math.max(1, page), totalPages.value)
  if (props.disabled || normalized === props.page) return
  emit('change', normalized)
}
</script>

<style scoped lang="scss">
.pagination { display: flex; align-items: center; justify-content: space-between; gap: 16px; padding-top: 18px; color: var(--color-text-tertiary); font-size: 12px; }
.total-label { flex: none; }
.mobile-page-label { display: none; }
.page-controls, .page-numbers { display: flex; align-items: center; gap: 6px; }
.page-button { display: inline-flex; box-sizing: border-box; min-width: 40px; min-height: 40px; align-items: center; justify-content: center; gap: 4px; margin: 0; padding: 0 10px; border: 1px solid var(--color-border); border-radius: var(--radius-md); background: var(--color-surface); color: var(--color-text-secondary); font-size: 12px; line-height: 1; &::after { border: 0; } &[disabled] { opacity: 0.42; } }
.page-number { padding: 0 6px; &.active { border-color: var(--color-primary); background: var(--color-primary); color: #fff; } }
.page-ellipsis { display: flex; width: 24px; height: 40px; align-items: center; justify-content: center; color: var(--color-text-tertiary); }
/* #ifdef H5 */
.page-button:hover:not([disabled]):not(.active) { border-color: var(--color-primary-border); color: var(--color-primary); background: var(--color-primary-light); }
/* #endif */
@media screen and (max-width: 768px) {
  .pagination { flex-wrap: wrap; gap: 10px; }
  .mobile-page-label { display: block; }
  .page-controls { width: 100%; justify-content: space-between; }
  .page-numbers { flex: 1; justify-content: center; }
  .page-number, .page-ellipsis { display: none; }
  .page-number.active { display: inline-flex; }
  .direction-button { min-height: 40px; }
}
@media screen and (max-width: 380px) {
  .direction-button { padding: 0 8px; font-size: 11px; }
}
</style>