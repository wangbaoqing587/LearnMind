<script setup lang="ts">
import { computed } from 'vue'
import type { UsageCosts } from '../api/types'
import { count, money, hasCost } from '../utils/modelUsage'
import { ChevronRightIcon } from '../icons'
const props = defineProps<{ row: UsageCosts }>()
const lines = computed(() =>
  [
    { label: '输入（未命中）', value: props.row.InputCost },
    { label: '输入（命中）', value: props.row.CachedInputCost },
    { label: '输出', value: props.row.OutputCost },
    { label: '未拆分', value: props.row.OtherCost },
  ].filter((line) => line.value != null),
)
</script>
<template>
  <details v-if="lines.length || row.UnpricedTokens" class="cost">
    <summary :aria-label="'费用明细 ' + money(row.Cost, hasCost(row))">
      {{ money(row.Cost, hasCost(row)) }}<ChevronRightIcon aria-hidden="true" />
    </summary>
    <div class="breakdown">
      <div v-for="line in lines" :key="line.label">
        <span>{{ line.label }}</span>{{ money(line.value!, true) }}
      </div>
      <div v-if="row.UnpricedTokens"><span>未计价</span>{{ count(row.UnpricedTokens) }} Token</div>
    </div>
  </details>
  <template v-else>{{ money(row.Cost) }}</template>
</template>
<style scoped>
.cost summary {
  margin: 0;
  list-style: none;
  color: var(--brand);
  display: flex;
  justify-content: flex-end;
  gap: 3px;
  align-items: center;
  border-radius: 4px;
}
.cost summary::-webkit-details-marker {
  display: none;
}
.cost[open] summary svg {
  transform: rotate(90deg);
}
.breakdown {
  padding: 7px 10px;
  background: #f6f7fc;
  font-size: 12px;
  border-radius: 8px;
  margin-top: 6px;
}
.breakdown div {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  line-height: 1.85;
}
.breakdown span {
  color: var(--muted);
}
</style>
