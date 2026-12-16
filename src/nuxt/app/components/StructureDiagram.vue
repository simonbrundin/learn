<template>
  <svg
    class="diagram"
    viewBox="0 0 260 112"
    role="img"
    :aria-label="ariaLabel"
    :style="{ '--dlang': color }"
  >
    <template v-for="(el, i) in shapes" :key="i">
      <rect
        v-if="el.t === 'rect'"
        :x="el.x"
        :y="el.y"
        :width="el.w"
        :height="el.h"
        :class="el.cls"
      />
      <circle
        v-else-if="el.t === 'circle'"
        :cx="el.cx"
        :cy="el.cy"
        :r="el.r"
        :class="el.cls"
      />
      <line
        v-else-if="el.t === 'line'"
        :x1="el.x1"
        :y1="el.y1"
        :x2="el.x2"
        :y2="el.y2"
        :class="el.cls"
      />
      <text
        v-else-if="el.t === 'text'"
        :x="el.x"
        :y="el.y"
        :class="el.cls"
        :text-anchor="el.anchor"
      >
        {{ el.s }}
      </text>
    </template>
  </svg>
</template>

<script setup lang="ts">
type Lang = 'rust' | 'java' | 'js' | 'go'

interface El {
  t: 'rect' | 'circle' | 'line' | 'text'
  cls: string
  x?: number
  y?: number
  w?: number
  h?: number
  cx?: number
  cy?: number
  r?: number
  x1?: number
  y1?: number
  x2?: number
  y2?: number
  s?: string
  anchor?: string
}

const props = defineProps<{
  kind: string
  lang: Lang
  label?: string
}>()

const COLORS: Record<Lang, string> = {
  rust: '#c97f5a',
  java: '#8fae86',
  js: '#99a096',
  go: '#e2a582',
}

const color = computed(() => COLORS[props.lang])
const ariaLabel = computed(() => props.label ?? 'Diagram av datastrukturen')

const rect = (x: number, y: number, w: number, h: number, cls = 'box'): El => ({
  t: 'rect', cls, x, y, w, h,
})
const circle = (cx: number, cy: number, r: number, cls = 'box'): El => ({
  t: 'circle', cls, cx, cy, r,
})
const line = (x1: number, y1: number, x2: number, y2: number, cls = 'ln'): El => ({
  t: 'line', cls, x1, y1, x2, y2,
})
const text = (x: number, y: number, s: string, cls = 'lbl', anchor = 'middle'): El => ({
  t: 'text', cls, x, y, s, anchor,
})

// Alla arketyper ritas på samma canvas (260x112) så de kan staplas lika.
const ARCHETYPES: Record<string, () => El[]> = {
  // Ordnad sekvens med index.
  array: () => {
    const out: El[] = [line(10, 47, 32, 47), text(21, 38, 'head', 'lbl')]
    for (let i = 0; i < 4; i++) {
      const x = 36 + i * 54
      out.push(rect(x, 28, 46, 38, i === 0 ? 'hi' : 'box'))
      out.push(text(x + 23, 52, String(i), 'val'))
      out.push(text(x + 23, 86, `i=${i}`, 'lbl'))
    }
    return out
  },

  // Noder med pekare till nästa.
  linked: () => {
    const out: El[] = []
    const vals = ['a', 'b', 'c']
    for (let i = 0; i < 3; i++) {
      const x = 14 + i * 82
      out.push(rect(x, 32, 58, 36, i === 0 ? 'hi' : 'box'))
      out.push(text(x + 16, 55, vals[i], 'val'))
      out.push(circle(x + 44, 50, 7, 'dot'))
      if (i < 2) {
        out.push(line(x + 51, 50, x + 78, 50, 'ln'))
      }
    }
    out.push(text(233, 55, 'nil', 'lbl'))
    out.push(text(43, 90, 'värde', 'lbl'))
    out.push(text(87, 90, 'nästa', 'lbl'))
    return out
  },

  // Nyckel kringas till värde via hash.
  map: () => {
    const out: El[] = []
    const rows = [
      ['nyckel', 'värde'],
      ['nyckel', 'värde'],
    ]
    rows.forEach(([k, v], i) => {
      const y = 16 + i * 44
      out.push(rect(12, y, 76, 32, i === 0 ? 'hi' : 'box'))
      out.push(text(50, y + 21, k, 'val'))
      out.push(line(92, y + 16, 166, y + 16, 'ln'))
      out.push(text(129, y + 8, 'hash()', 'lbl'))
      out.push(rect(170, y, 76, 32, 'box'))
      out.push(text(208, y + 21, v, 'val'))
    })
    return out
  },

  // Mängd: överlappande cirklar.
  set: () => {
    const out: El[] = []
    const xs = [78, 130, 182]
    xs.forEach((x, i) => {
      out.push(circle(x, 52, 30, i === 0 ? 'hi' : 'box'))
    })
    out.push(text(78, 57, 'a', 'val'))
    out.push(text(130, 57, 'b', 'val'))
    out.push(text(182, 57, 'c', 'val'))
    out.push(text(130, 100, 'inga dubbletter', 'lbl'))
    return out
  },

  // Deque: kan läggas in och tas ut i båda ändar.
  deque: () => {
    const out: El[] = [line(8, 47, 30, 47), text(19, 38, 'front', 'lbl')]
    for (let i = 0; i < 4; i++) {
      const x = 34 + i * 50
      out.push(rect(x, 28, 42, 38, i === 0 ? 'hi' : 'box'))
      out.push(text(x + 21, 52, String(i), 'val'))
    }
    out.push(line(238, 47, 258, 47), text(238, 38, 'back', 'lbl'))
    return out
  },

  // Stapel: push/pop i toppen.
  stack: () => {
    const out: El[] = []
    for (let i = 0; i < 3; i++) {
      const y = 68 - i * 26
      out.push(rect(96, y, 68, 24, i === 2 ? 'hi' : 'box'))
      out.push(text(130, y + 17, `v${i}`, 'val'))
    }
    out.push(line(80, 55, 80, 24), text(74, 42, 'push', 'lbl', 'end'))
    out.push(line(182, 55, 182, 24), text(188, 42, 'pop', 'lbl', 'start'))
    return out
  },

  // Binär heap: minsta värdet i roten.
  heap: () => {
    const pos: [number, number][] = [
      [130, 20],
      [86, 52],
      [174, 52],
      [60, 84],
      [112, 84],
      [148, 84],
      [200, 84],
    ]
    const out: El[] = []
    const edges: [number, number][] = [
      [0, 1], [0, 2], [1, 3], [1, 4], [2, 5], [2, 6],
    ]
    edges.forEach(([a, b]) => {
      out.push(line(pos[a][0], pos[a][1], pos[b][0], pos[b][1], 'ln'))
    })
    pos.forEach(([x, y], i) => {
      out.push(circle(x, y, 14, i === 0 ? 'hi' : 'node'))
      out.push(text(x, y + 4, String(i + 1), 'val'))
    })
    return out
  },

  // Sorterat binärträd.
  tree: () => {
    const pos: [number, number][] = [
      [130, 20],
      [86, 52],
      [174, 52],
      [60, 84],
      [112, 84],
      [148, 84],
      [200, 84],
    ]
    const keys = ['8', '3', '12', '1', '5', '10', '15']
    const out: El[] = []
    const edges: [number, number][] = [
      [0, 1], [0, 2], [1, 3], [1, 4], [2, 5], [2, 6],
    ]
    edges.forEach(([a, b]) => {
      out.push(line(pos[a][0], pos[a][1], pos[b][0], pos[b][1], 'ln'))
    })
    pos.forEach(([x, y], i) => {
      out.push(circle(x, y, 14, i === 0 ? 'hi' : 'node'))
      out.push(text(x, y + 4, keys[i], 'val'))
    })
    return out
  },

  // Post med namngivna fält.
  struct: () => {
    const out: El[] = [rect(16, 20, 228, 72, 'hi')]
    const fields = ['x: f64', 'y: f64', 'name: String']
    fields.forEach((f, i) => {
      const y = 44 + i * 24
      if (i > 0) {
        out.push(line(16, y - 12, 244, y - 12, 'ln'))
      }
      out.push(text(30, y, f, 'val', 'start'))
    })
    return out
  },

  // Optionellt värde: värde eller inget.
  option: () => {
    const out: El[] = []
    out.push(rect(14, 34, 106, 42, 'hi'))
    out.push(text(67, 60, 'värde', 'val'))
    out.push(circle(196, 55, 30, 'dash'))
    out.push(text(196, 60, 'inget', 'val'))
    return out
  },

  // Resultat: lyckades eller fel.
  result: () => {
    const out: El[] = []
    out.push(rect(10, 34, 100, 42, 'hi'))
    out.push(text(60, 60, 'värde', 'val'))
    out.push(line(114, 55, 150, 55, 'ln'))
    out.push(rect(154, 34, 96, 42, 'box'))
    out.push(text(202, 60, 'fel', 'val'))
    return out
  },

  // Par/tupel.
  tuple: () => {
    const out: El[] = [
      line(14, 26, 14, 82, 'br'),
      line(246, 26, 246, 82, 'br'),
      line(14, 26, 26, 26, 'br'),
      line(14, 82, 26, 82, 'br'),
      line(246, 26, 234, 26, 'br'),
      line(246, 82, 234, 82, 'br'),
      rect(32, 34, 82, 40, 'hi'),
      rect(146, 34, 82, 40, 'box'),
      text(73, 59, 'a', 'val'),
      text(187, 59, 'b', 'val'),
    ]
    return out
  },

  // Delat ägande: två ägare, en resurs.
  ownership: () => {
    const out: El[] = []
    out.push(rect(94, 40, 72, 38, 'hi'))
    out.push(text(130, 64, 'T', 'val'))
    out.push(rect(10, 12, 66, 26, 'box'))
    out.push(text(43, 30, 'ägare 1', 'val'))
    out.push(rect(184, 12, 66, 26, 'box'))
    out.push(text(217, 30, 'ägare 2', 'val'))
    out.push(line(43, 38, 108, 46, 'ln'))
    out.push(line(217, 38, 152, 46, 'ln'))
    out.push(text(130, 100, 'referensräknare', 'lbl'))
    return out
  },

  // Pekare/referens till ett objekt.
  pointer: () => {
    const out: El[] = []
    out.push(rect(16, 12, 74, 26, 'box'))
    out.push(text(53, 30, 'variabel', 'val'))
    out.push(rect(140, 48, 92, 40, 'hi'))
    out.push(text(186, 73, 'objekt', 'val'))
    out.push(line(90, 25, 150, 52, 'ln'))
    out.push(text(120, 46, 'pekar', 'lbl'))
    return out
  },

  // Kanal: producent -> kanal -> konsument.
  channel: () => {
    const out: El[] = []
    out.push(rect(6, 38, 62, 32, 'box'))
    out.push(text(37, 59, 'send', 'val'))
    out.push(rect(102, 38, 56, 32, 'hi'))
    out.push(text(130, 59, 'chan', 'val'))
    out.push(rect(192, 38, 62, 32, 'box'))
    out.push(text(223, 59, 'recv', 'val'))
    out.push(line(70, 54, 98, 54, 'ln'))
    out.push(line(160, 54, 188, 54, 'ln'))
    return out
  },

  // Delat läge med lås.
  shared: () => {
    const out: El[] = []
    out.push(rect(92, 34, 76, 44, 'hi'))
    out.push(text(130, 64, 'T', 'val'))
    out.push(text(130, 100, 'lås / atomiskt', 'lbl'))
    out.push(rect(8, 12, 62, 24, 'box'))
    out.push(text(39, 29, 'tråd 1', 'val'))
    out.push(rect(190, 12, 62, 24, 'box'))
    out.push(text(221, 29, 'tråd 2', 'val'))
    out.push(line(39, 36, 104, 40, 'ln'))
    out.push(line(221, 36, 156, 40, 'ln'))
    return out
  },

  // Saknas i språket.
  none: () => {
    const out: El[] = []
    out.push(rect(40, 30, 180, 52, 'dash'))
    out.push(text(130, 56, 'finns inte inbyggt', 'val'))
    out.push(text(130, 72, 'bygg själv eller använd ett paket', 'lbl'))
    return out
  },
}

const shapes = computed<El[]>(() => {
  const make = ARCHETYPES[props.kind]
  return make ? make() : ARCHETYPES.none()
})
</script>

<style scoped>
.diagram {
  width: 100%;
  height: auto;
  max-width: 260px;
  display: block;
  background: var(--bg);
  border: 1px solid var(--line);
  border-radius: var(--radius);
  padding: 4px;
}

.box,
.hi,
.node,
.dash {
  fill: var(--panel-2);
  stroke: var(--line-strong);
  stroke-width: 1.2;
}

.hi {
  stroke: var(--dlang);
  stroke-width: 1.6;
  fill: var(--panel);
}

.node {
  fill: var(--panel-2);
  stroke: var(--line-strong);
}

.dash {
  fill: none;
  stroke: var(--line-strong);
  stroke-dasharray: 4 3;
}

.dot {
  fill: var(--bg);
  stroke: var(--dlang);
  stroke-width: 1.2;
}

.ln {
  stroke: var(--line-strong);
  stroke-width: 1.3;
}

.br {
  stroke: var(--text-dim);
  stroke-width: 1.3;
}

.lbl {
  fill: var(--text-dim);
  font-family: var(--mono, ui-monospace, monospace);
  font-size: 8px;
}

.val {
  fill: var(--text);
  font-family: var(--mono, ui-monospace, monospace);
  font-size: 9px;
}
</style>
