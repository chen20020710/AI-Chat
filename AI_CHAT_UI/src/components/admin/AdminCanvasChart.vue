<template>
  <view class="canvas-chart">
    <view :id="`${canvasId}-wrapper`" class="canvas-wrapper">
      <canvas
        :id="canvasId"
        :canvas-id="canvasId"
        class="chart-canvas"
        role="img"
        aria-label="后台统计数据图表"
        :style="{ height: `${height}px` }"
      />
    </view>
    <view v-if="series.length > 1" class="chart-legend">
      <view v-for="item in series" :key="item.name" class="legend-item">
        <view class="legend-mark" :style="{ backgroundColor: item.color }" />
        <text>{{ item.name }}</text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { getCurrentInstance, nextTick, onMounted, onUnmounted, watch } from 'vue'
import type { AdminChartSeries } from '@/types'


const props = withDefaults(
  defineProps<{
    canvasId: string
    labels: string[]
    series: AdminChartSeries[]
    type?: 'line' | 'bar'
    height?: number
  }>(),
  { type: 'line', height: 220 },
)

type CanvasContext = ReturnType<typeof uni.createCanvasContext>

const instance = getCurrentInstance()
let resizeTimer: ReturnType<typeof setTimeout> | undefined

function compactNumber(value: number): string {
  if (value >= 1000000) return `${Number((value / 1000000).toFixed(1))}m`
  if (value >= 1000) return `${Number((value / 1000).toFixed(1))}k`
  return String(Math.round(value))
}

function niceMaximum(value: number): number {
  if (value <= 0) return 1
  const magnitude = 10 ** Math.floor(Math.log10(value))
  return Math.ceil(value / magnitude) * magnitude
}

function drawLineChart(context: CanvasContext, width: number, height: number): void {
  const padding = { left: 44, right: 14, top: 16, bottom: 30 }
  const plotWidth = Math.max(1, width - padding.left - padding.right)
  const plotHeight = Math.max(1, height - padding.top - padding.bottom)
  const maximum = niceMaximum(Math.max(0, ...props.series.flatMap((item) => item.data)))

  context.setFontSize(10)
  for (let index = 0; index <= 4; index += 1) {
    const y = padding.top + (plotHeight * index) / 4
    context.beginPath()
    context.setStrokeStyle('#eceef2')
    context.moveTo(padding.left, y)
    context.lineTo(width - padding.right, y)
    context.stroke()
    context.setFillStyle('#a0a6b4')
    const tick = maximum - (maximum * index) / 4
    context.fillText(compactNumber(tick), 2, y + 3)
  }

  const labelStep = Math.max(1, Math.ceil(props.labels.length / 5))
  props.labels.forEach((label, index) => {
    if (index % labelStep !== 0 && index !== props.labels.length - 1) return
    const x = padding.left + (props.labels.length <= 1 ? plotWidth / 2 : (plotWidth * index) / (props.labels.length - 1))
    context.setFillStyle('#a0a6b4')
    const text = label.length > 8 ? label.slice(-5) : label
    const textX = Math.min(Math.max(2, x - 15), width - 38)
    context.fillText(text, textX, height - 8)
  })

  props.series.forEach((item) => {
    if (item.data.length === 0) return
    context.beginPath()
    context.setStrokeStyle(item.color)
    item.data.forEach((value, index) => {
      const x = padding.left + (item.data.length <= 1 ? plotWidth / 2 : (plotWidth * index) / (item.data.length - 1))
      const y = padding.top + plotHeight - (Math.max(0, value) / maximum) * plotHeight
      if (index === 0) context.moveTo(x, y)
      else context.lineTo(x, y)
    })
    context.stroke()

    item.data.forEach((value, index) => {
      if (item.data.length > 12 && index !== item.data.length - 1 && value === 0) return
      const x = padding.left + (item.data.length <= 1 ? plotWidth / 2 : (plotWidth * index) / (item.data.length - 1))
      const y = padding.top + plotHeight - (Math.max(0, value) / maximum) * plotHeight
      context.beginPath()
      context.setFillStyle(item.color)
      context.arc(x, y, 2.2, 0, Math.PI * 2)
      context.fill()
    })
  })
}

function drawBarChart(context: CanvasContext, width: number, height: number): void {
  const values = props.series[0]?.data || []
  const maximum = niceMaximum(Math.max(0, ...values))
  const labelWidth = Math.min(96, Math.max(64, width * 0.24))
  const valueWidth = 46
  const plotWidth = Math.max(1, width - labelWidth - valueWidth - 20)
  const rowHeight = height / Math.max(1, props.labels.length)
  const barHeight = Math.min(16, Math.max(7, rowHeight * 0.32))
  context.setFontSize(10)

  props.labels.forEach((label, index) => {
    const centerY = rowHeight * index + rowHeight / 2
    const value = Math.max(0, values[index] || 0)
    context.setFillStyle('#606575')
    const shortLabel = label.length > 10 ? `${label.slice(0, 9)}…` : label
    context.fillText(shortLabel, 0, centerY + 3)
    context.setFillStyle('#f0f1f4')
    context.fillRect(labelWidth, centerY - barHeight / 2, plotWidth, barHeight)
    context.setFillStyle(props.series[0]?.color || '#4f46e5')
    context.fillRect(labelWidth, centerY - barHeight / 2, Math.max(value > 0 ? 2 : 0, (value / maximum) * plotWidth), barHeight)
    context.setFillStyle('#606575')
    context.fillText(compactNumber(value), labelWidth + plotWidth + 8, centerY + 3)
  })
}

function draw(): void {
  if (!props.canvasId || props.labels.length === 0) return
  uni.createSelectorQuery()
    .in(instance?.proxy)
    .select(`#${props.canvasId}-wrapper`)
    .boundingClientRect((rect) => {
      const bounds = rect as { width?: number } | null
      const width = Math.max(240, Math.round(bounds?.width || 300))
      const context = uni.createCanvasContext(props.canvasId, instance?.proxy || undefined)
      context.clearRect(0, 0, width, props.height)
      if (props.type === 'bar') drawBarChart(context, width, props.height)
      else drawLineChart(context, width, props.height)
      context.draw()
    })
    .exec()
}

function scheduleDraw(): void {
  if (resizeTimer) clearTimeout(resizeTimer)
  resizeTimer = setTimeout(() => nextTick(draw), 60)
}

watch(() => [props.labels, props.series, props.type, props.height], scheduleDraw, { deep: true })

onMounted(() => {
  scheduleDraw()
  // #ifdef H5
  uni.onWindowResize(scheduleDraw)
  // #endif
})
onUnmounted(() => {
  if (resizeTimer) clearTimeout(resizeTimer)
  // #ifdef H5
  uni.offWindowResize(scheduleDraw)
  // #endif
})
</script>

<style scoped lang="scss">
.canvas-chart, .canvas-wrapper { width: 100%; }
.chart-canvas { display: block; width: 100%; }
.chart-legend { display: flex; flex-wrap: wrap; justify-content: center; gap: 14px; margin-top: 10px; color: var(--color-text-tertiary); font-size: 11px; }
.legend-item { display: flex; align-items: center; gap: 5px; }
.legend-mark { width: 7px; height: 7px; border-radius: var(--radius-round); }
</style>