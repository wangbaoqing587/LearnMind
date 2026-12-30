<script setup lang="ts">
import { AddIcon, MinusIcon } from '../icons'
import { computed, ref, useId } from 'vue'
import { Graph, layout, type Point } from '@dagrejs/dagre'
import type { Concept } from '../api/types'

const props = defineProps<{ title: string; concepts: Concept[] }>()
const marker = useId()
const selected = ref('')
const current = computed(() => props.concepts.find((k) => k.ID === selected.value) ?? props.concepts[0])
const zoom = ref(100)
const width = 168,
  height = 86
const diagram = computed(() => {
  const g = new Graph()
    .setGraph({ rankdir: 'LR', nodesep: 24, ranksep: 64, marginx: 24, marginy: 24 })
    .setDefaultEdgeLabel(() => ({}))
  const names = new Map(props.concepts.map((k) => [k.ID, k.Name]))
  for (const k of props.concepts) g.setNode(k.ID, { width, height })
  for (const k of props.concepts) for (const id of k.Requires ?? []) if (names.has(id)) g.setEdge(id, k.ID)
  layout(g)
  const edges = g.edges().map((e) => ({
    ...e,
    points: g
      .edge(e)
      .points.map((p: Point) => p.x + ',' + p.y)
      .join(' '),
  }))
  return {
    width: g.graph().width,
    height: g.graph().height,
    edges,
    names,
    nodes: props.concepts.map((k) => ({ k, x: g.node(k.ID).x - width / 2, y: g.node(k.ID).y - height / 2 })),
  }
})
</script>
<template>
  <article class="card">
    <div class="row wrap">
      <h2 class="grow">{{ title }}</h2>
      <small>{{ concepts.length }} 个知识点</small>
      <div class="tools">
        <button aria-label="缩小图谱" :disabled="zoom <= 40" @click="zoom -= 20"><MinusIcon /></button>
        <button aria-label="恢复原始大小" @click="zoom = 100">{{ zoom }}%</button>
        <button aria-label="放大图谱" :disabled="zoom >= 160" @click="zoom += 20"><AddIcon /></button>
      </div>
    </div>
    <template v-if="current">
      <div class="viewport" role="group" :aria-label="title + '知识图谱'">
        <div
          class="frame"
          :style="{
            width: (diagram.width * zoom) / 100 + 'px',
            height: (diagram.height * zoom) / 100 + 'px',
          }"
        >
          <div
            class="plane"
            :style="{
              width: diagram.width + 'px',
              height: diagram.height + 'px',
              transform: 'scale(' + zoom / 100 + ')',
            }"
          >
            <svg width="100%" height="100%" aria-hidden="true">
              <defs>
                <marker
                  v-for="i in [0, 1]"
                  :id="marker + i"
                  markerWidth="8"
                  markerHeight="8"
                  refX="7"
                  refY="4"
                  orient="auto"
                  markerUnits="userSpaceOnUse"
                >
                  <path d="M0 0L8 4L0 8Z" :fill="i ? 'var(--brand)' : '#8795b6'" />
                </marker>
              </defs>
              <template v-for="edge in diagram.edges">
                <polyline
                  v-for="active in [edge.v === current.ID || edge.w === current.ID]"
                  :points="edge.points"
                  fill="none"
                  stroke-linejoin="round"
                  :stroke="active ? 'var(--brand)' : '#a3afca'"
                  :stroke-width="active ? 2.5 : 1.5"
                  :marker-end="'url(#' + marker + Number(active) + ')'"
                />
              </template>
            </svg>
            <button
              v-for="{ k, x, y } in diagram.nodes"
              :key="k.ID"
              class="node"
              :style="{ left: x + 'px', top: y + 'px', width: width + 'px', height: height + 'px' }"
              :aria-pressed="current.ID === k.ID"
              :title="k.Name"
              @click="selected = k.ID"
            >
              <b>{{ k.Name }}</b><small><slot name="status" :concept="k" /></small>
            </button>
          </div>
        </div>
      </div>
      <div class="row wrap details">
        <div class="grow" aria-live="polite">
          <b>{{ current.Name }}</b>
          <slot name="chapters" :concept="current" />
          <small v-if="current.Requires?.length"
            >前置知识点 · {{ current.Requires.map((id) => diagram.names.get(id)).join('、') }}</small
          >
          <p>{{ current.Explanation }}</p>
        </div>
        <slot name="actions" :concept="current" />
      </div>
    </template>
    <small v-else>暂无知识点</small>
  </article>
</template>
<style scoped>
h2 {
  margin: 0;
}
.tools {
  display: flex;
  gap: 4px;
}
.tools button {
  min-height: 32px;
  padding: 4px 9px;
  font-size: 14px;
}
.viewport {
  overflow: auto;
  max-height: 52vh;
  border: 1px solid var(--line);
  border-radius: 14px;
  background: radial-gradient(#dde2ef 1px, transparent 1px) center/18px 18px #f8faff;
  margin: 18px 0;
}
.frame {
  position: relative;
  margin: auto;
  overflow: hidden;
}
.plane {
  position: absolute;
  transform-origin: 0 0;
}
.node {
  position: absolute;
  flex-direction: column;
  gap: 4px;
  padding: 8px;
  box-shadow: 0 3px 8px #29376d0d;
}
.node b {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
.node[aria-pressed='true'] {
  background: var(--wash);
  border: 2px solid var(--brand);
  color: var(--brand);
}
.node:hover {
  box-shadow: 0 0 0 3px var(--wash);
}
.node:focus-visible {
  outline: var(--lm-focus);
  outline-offset: 3px;
}
.details .grow {
  flex: 1 1 300px;
}
.details p {
  margin: 4px 0 0;
  font-size: 14px;
}
</style>
