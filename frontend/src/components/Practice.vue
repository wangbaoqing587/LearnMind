<script setup lang="ts">
import AppSelect from './AppSelect.vue'
import { ref, computed } from 'vue'
import Dialog from './Dialog.vue'
import { useWorkspace } from '../workspace'
const s = useWorkspace(),
  p = s.practice!
const c = p.course || (p.task ? s.course(p.task.CourseID) : null)
const chapter = ref(
    p.task?.Chapter ??
      Math.max(0, c?.Chapters.findIndex((ch) => ch.Concepts.some((k) => k.ID === p.concept)) ?? 0),
  ),
  concept = ref(p.concept || ''),
  count = ref(5),
  difficulty = ref('基础'),
  kinds = ref(['单选', '多选', '判断'])
const reuse = ref(false)
const weights = ref<Record<string, number>>({ 单选: 1, 多选: 1, 判断: 1 })
const distribution = computed(() => {
  const active = kinds.value
  if (!active.length) return []
  const total = active.reduce((sum, k) => sum + weights.value[k], 0)
  if (
    !total ||
    count.value < 1 ||
    count.value > 100 ||
    active.some((k) => !Number.isInteger(weights.value[k]) || weights.value[k] < 1)
  )
    return []
  const out: string[] = []
  const actual: Record<string, number> = {}
  for (let i = 1; i <= count.value; i++) {
    const key = active.reduce(
      (best, k) =>
        (weights.value[k] * i) / total - (actual[k] || 0) >
        (weights.value[best] * i) / total - (actual[best] || 0)
          ? k
          : best,
      active[0],
    )
    actual[key] = (actual[key] || 0) + 1
    out.push(key)
  }
  return out
})
const options = computed(() => c?.Chapters[chapter.value].Concepts || [])
function start() {
  const data = {
    Practice: true,
    Reuse: reuse.value,
    CourseID: c?.ID,
    DocumentID: p.doc,
    Chapter: chapter.value,
    Concepts: concept.value ? [concept.value] : [],
    Count: count.value,
    Difficulty: difficulty.value,
    Kinds: distribution.value,
  }
  if (s.page === 'reader') {
    s.practice = undefined
    return s.backgroundPaper(data)
  }
  s.run(() => s.start(data), '生成练习并核验答案…')
}
</script>
<template>
  <Dialog title="自主练习" @close="s.practice = undefined"
    ><p>练习成绩仅供参考，不影响正式任务进度。</p>
    <template v-if="c">
      <label
        >章节<AppSelect
          v-model="chapter"
          label="章节"
          :options="c.Chapters.map((ch, i) => ({ value: i, label: ch.Title }))"
          @change="concept = ''"
      /></label>
      <label
        >知识点<AppSelect
          label="知识点"
          v-model="concept"
          :options="[
            { value: '', label: '本章全部' },
            ...options.map((k) => ({ value: k.ID, label: k.Name })),
          ]"
      /></label>
    </template>
    <div class="row practice-fields">
      <label
        >难度<AppSelect
          label="难度"
          v-model="difficulty"
          :options="['基础', '进阶', '挑战'].map((label) => ({ value: label, label }))"
      /></label>
      <label>题数<input type="number" min="1" max="100" v-model.number="count" /></label>
    </div>
    <div class="row wrap practice-kinds">
      <label class="row" v-for="k in ['单选', '多选', '判断']" :key="k">
        <input type="checkbox" v-model="kinds" :value="k" />{{ k }}
      </label>
    </div>
    <small>题型比例（按权重分配）</small>
    <div class="row practice-fields">
      <label v-for="k in kinds" :key="k"
        >{{ k }} · {{ distribution.filter((t) => t === k).length }} 题<input
          type="number"
          min="1"
          max="100"
          v-model.number="weights[k]"
      /></label>
    </div>
    <label class="row"><input type="checkbox" v-model="reuse" />优先复习已验证的题目</label>
    <small>缺少的题目将通过个人模型生成并复核，可能产生费用。</small>
    <button :disabled="!distribution.length" class="primary full" @click="start">生成练习</button>
  </Dialog>
</template>
<style scoped>
.practice-fields > label {
  flex: 1;
  min-width: 0;
  margin: 8px 0;
}
.practice-kinds {
  gap: 20px;
  margin: 12px 0 20px;
}
.practice-kinds label {
  margin: 0;
}
.full {
  margin: 20px 0 0;
}
</style>
