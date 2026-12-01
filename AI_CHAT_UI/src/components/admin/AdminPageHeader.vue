<template>
  <view class="page-header">
    <view class="header-copy">
      <text class="page-title">{{ title }}</text>
      <text v-if="description" class="page-description">{{ description }}</text>
    </view>
    <view v-if="$slots.actions" class="header-actions"><slot name="actions" /></view>
  </view>
</template>

<script setup lang="ts">
defineProps<{
  title: string
  description?: string
}>()
</script>

<style scoped lang="scss">
.page-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 24px;
  margin-bottom: 24px;
}

.header-copy {
  display: flex;
  min-width: 0;
  flex: 1;
  flex-direction: column;
}

.page-title {
  color: var(--color-text);
  font-size: 25px;
  font-weight: 700;
  letter-spacing: -0.4px;
  line-height: 1.35;
}

.page-description {
  margin-top: 7px;
  color: var(--color-text-secondary);
  font-size: 13px;
  line-height: 1.6;
}

.header-actions {
  display: flex;
  flex: none;
  align-items: center;
  gap: 10px;
}

@media screen and (max-width: 767px) {
  .page-header {
    gap: 14px;
    margin-bottom: 20px;
  }

  .page-title {
    font-size: 22px;
  }

  .page-description {
    margin-top: 5px;
    font-size: 12px;
  }
}

@media screen and (max-width: 480px) {
  .page-header {
    align-items: stretch;
    flex-direction: column;
    gap: 14px;
  }

  .header-actions {
    width: 100%;
  }
}
</style>
