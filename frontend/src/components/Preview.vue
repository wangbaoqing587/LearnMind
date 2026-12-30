<script setup lang="ts">
import { nextTick, onMounted, onUnmounted, ref, computed } from 'vue'
import Dialog from './Dialog.vue'
import { useWorkspace } from '../workspace'
import type { Passage } from '../api/types'
import { openPDF } from '../utils/pdf'
import { download, original } from '../api/client'
const s = useWorkspace(),
  d = s.documentByID(s.preview!.id)!
const parts = ref<Passage[]>([]),
  line = ref(s.preview!.line || 1),
  page = ref(1),
  canvas = ref<HTMLCanvasElement>(),
  scrollbox = ref<HTMLElement>()
let pdf: Awaited<ReturnType<typeof openPDF>> | undefined
const rendering = ref(true)
const isPDF = computed(() => d.Format === 'pdf')
async function locate(byPage = false) {
  rendering.value = true
  try {
    if (byPage) {
      line.value = parts.value.find((p) => p.Page === page.value)?.Number || 1
    }
    const part = parts.value[line.value - 1]
    if (!part) return
    page.value = part.Page
    await nextTick()
    scrollbox.value?.querySelector('.target')?.scrollIntoView({ block: 'center' })
    if (isPDF.value && canvas.value) {
      pdf ??= await openPDF(await original(d.ID))
      const pg = await pdf.getPage(page.value)
      const vp = pg.getViewport({ scale: 1.2 })
      const el = canvas.value
      if (!el) return
      el.height = vp.height
      el.width = vp.width
      await pg.render({ canvas: el, viewport: vp }).promise
    }
  } catch (e) {
    s.error(e)
  } finally {
    rendering.value = false
  }
}
onMounted(async () => {
  try {
    parts.value = await s.passages(d.ID)
    await locate()
  } catch (e) {
    s.error(e)
  }
})
onUnmounted(() => pdf?.loadingTask.destroy())
</script>
<template>
  <Dialog :title="d.Name + ' · v' + d.Version" wide @close="s.preview = undefined">
    <div class="row">
      <label class="row" v-if="isPDF"
        >页码<input
          type="number"
          :disabled="rendering"
          min="1"
          v-model.number="page"
          @change="locate(true)" /></label
      ><label class="row"
        >段落<input
          type="number"
          :disabled="rendering"
          min="1"
          :max="parts.length"
          v-model.number="line"
          @change="locate()" /></label
      ><button @click="s.run(async () => download(await original(d.ID), d.Name))">下载原件</button>
    </div>
    <div class="row">
      <div v-if="isPDF" class="scroller"><canvas ref="canvas" style="width: 100%"></canvas></div>
      <div class="scroller" ref="scrollbox">
        <p
          v-for="p in parts"
          :key="p.Number"
          class="line"
          :class="{ target: p.Number === line }"
          @click="
            () => {
              line = p.Number
              locate()
            }
          "
        >
          <small>{{ p.Page ? 'P' + p.Page + ' · ' : '' }}¶{{ p.Number }}</small
          >{{ p.Text }}
        </p>
      </div>
    </div></Dialog
  >
</template>
