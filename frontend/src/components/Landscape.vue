<template>
  <svg viewBox="0 0 620 450" fill="none" aria-hidden="true" class="scene">
    <defs>
      <linearGradient id="river" x1="0" x2=".25" y1="1" y2="0">
        <stop stop-color="#6977ee" />
        <stop offset="1" stop-color="#ecddff" />
      </linearGradient>
      <linearGradient id="page" x1=".9" y1="1" x2=".1" y2="0">
        <stop stop-color="#c5caff" />
        <stop offset=".7" stop-color="#ffffff" />
      </linearGradient>
    </defs>
    <circle cx="327" cy="195" r="172" stroke="#fff" stroke-opacity=".85" />
    <circle cx="327" cy="195" r="149" stroke="#fff" stroke-opacity=".6" stroke-dasharray="3 7" />
    <circle cx="392" cy="134" r="60" fill="#ffbd79" />
    <g stroke="#5351b6" stroke-linecap="round" stroke-width="3">
      <path d="M241 92q14 1 21 11 4-13 16-18m9-13q11 0 15 7 3-9 13-12m-127 58q9-1 15 6 3-8 12-11" />
    </g>
    <path
      d="M425 119h114q-7-12-32-11c-9-24-44-22-50 1-17-3-27 3-32 10M56 179h126q-9-12-36-13c-5-21-40-24-48 2-23-2-30 0-42 11"
      fill="white"
      opacity=".86"
    />
    <ellipse cx="309" cy="395" rx="250" ry="23" fill="#292b90" opacity=".12" />
    <path d="M40 332l225-51 315 54-142 63-113-2q-14 16-33 0l-134-4z" fill="#292883" />
    <path d="M54 309l255 10 255-10 1 25-135 51q-91-3-122 9-50-14-142-11L54 333z" fill="#afb1ec" />
    <path d="M52 309q134-71 257 15 130-79 257-15L424 378q-71-5-116 16-65-22-140-18z" fill="url(#page)" />
    <path
      d="M52 309L80 283l110-63 119 79 110-84 147 94-142 69q-71-5-116 16-65-22-140-18z"
      fill="url(#river)"
    />
    <path d="M80 283l119-91 28 17 84-82 60 70 43-24 122 121z" fill="#aab5fe" />
    <path d="M260 177l51-50 41 47-31-16-12 9-9-7z" fill="white" />
    <path d="M90 285l109-93-9 29 42-1 79-93-45 87 33 62z" fill="#8b96ef" />
    <path d="M213 261l112-63 21 6 76-39 120 121-159 8z" fill="#777de1" />
    <path d="M422 165l-21 47 23-5-31 64 149 15z" fill="#5c5ccc" />
    <path d="M90 260q133-20 229 27l-36 20-148 16-83-14z" fill="#5757c4" />
    <path d="M333 260q102-40 197 17l36 32-86 36-105-1-26-35 53-31z" fill="#4440a9" />
    <path
      d="M287 266q119-19 80 6-74 25-49 33 120 16 34 46-49 18-44 43-65-22-140-18 14-37 111-49 15-2 15-6-35-7-9-20 33-14 66-25 23-14-64-10"
      fill="#fff7e9"
    />
    <g fill="#282573">
      <path
        v-for="[x, y, h] in trees"
        :key="x"
        :d="'M' + x + ' ' + y + 'l' + -h * 0.22 + ' ' + h + 'h' + h * 0.44 + 'z'"
      />
    </g>
    <path d="M468 255v-50l33-12 27 18v50z" fill="#fff4ea" />
    <path d="M502 195v62l27 5v-50z" fill="#f9b572" />
    <path d="M453 212l27-28 26 5 33 29-11-3-26-19-13 21z" fill="#333387" />
    <path d="M486 235h-9v-14h9zm29 19h-7v-27h7z" fill="#4744b3" />
    <path d="M165 381q77-3 143 13 62-17 121-11M167 386q79 0 141 10 45-11 121-9" stroke="white" opacity=".8" />
  </svg>
</template>
<script setup lang="ts">
const trees = [
  [91, 208, 89],
  [119, 234, 78],
  [148, 260, 59],
  [173, 253, 55],
  [196, 268, 56],
  [230, 277, 32],
  [436, 214, 82],
  [457, 240, 62],
  [407, 252, 47],
  [523, 244, 74],
  [547, 219, 89],
  [385, 262, 28],
  [468, 290, 42],
]
</script>
