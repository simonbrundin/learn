<template>
  <div class="page">
    <header class="header">
      <div>
        <h1>Data structures</h1>
        <p class="subtitle">
          Samma koncept i Rust, Java, JavaScript och Go: namnet, kontraktet och koden.
        </p>
      </div>
      <NuxtLink to="/" class="back">← Kunskapsbasen</NuxtLink>
    </header>

    <section class="card" :style="{ '--i': 0 }">
      <h2>Så läser du sidan</h2>
      <div class="principles">
        <div class="principle">
          <span class="tag">Koncept först</span>
          <p>
            Varje avsnitt namnger en <strong>abstrakt datastruktur</strong> – operationerna
            och garantierna – innan den konkreta typen i respektive språk. Java gör
            uppdelningen explicit med gränssnitt (<code>List</code>, <code>Map</code>);
            Rust, Go och JavaScript namnger implementationen direkt.
          </p>
        </div>
        <div class="principle">
          <span class="tag">Ordning spelar roll</span>
          <p>
            ”Ordnad” kan betyda <em>insättningsordning</em>, <em>sorteringsordning</em> eller
            <em>godtycklig</em> ordning. Java och JavaScript itererar i insättningsordning;
            Rusts <code>HashMap</code> och GOs <code>map</code> garanterar ingen ordning.
          </p>
        </div>
        <div class="principle">
          <span class="tag">Kostnadsmodell</span>
          <p>
            Varje koncept listar kostnaden för sina kärnoperationer. Vanligvis är det
            O(1) för hash-baserad uppslagning och O(log n) för träd-baserad – skillnaden
            märks först i stor skala.
          </p>
        </div>
      </div>
    </section>

    <section class="card" :style="{ '--i': 1 }">
      <h2>Översikt</h2>
      <p class="hint">Typnamn per språk. Klicka på ett språk ovanför för att filtrera.</p>
      <div class="table-wrap">
        <table class="matrix">
          <thead>
            <tr>
              <th scope="col">Koncept</th>
              <th v-for="lang in langIds" :key="lang" scope="col" :class="lang">
                {{ langs[lang].label }}
              </th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="group in groups" :key="group.id">
              <th scope="row">{{ group.label }}</th>
              <td
                v-for="lang in langIds"
                :key="lang"
                :class="[lang, { missing: group.cells[lang].name === '—' }]"
              >
                {{ group.cells[lang].name }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>

    <nav class="filters" role="group" aria-label="Filtrera språk">
      <button
        v-for="lang in langIds"
        :key="lang"
        class="filter"
        :class="{ active: activeLang === lang }"
        :aria-pressed="activeLang === lang"
        @click="toggle(lang)"
      >
        {{ langs[lang].label }}
      </button>
        <button v-if="activeLang" class="filter clear" @click="activeLang = null">
        Visa alla
      </button>
    </nav>

    <section
      v-for="(group, index) in groups"
      :key="group.id"
      class="card"
      :style="{ '--i': index + 2 }"
    >
      <header class="group-head">
        <h2>{{ group.label }}</h2>
        <p class="hint">{{ group.desc }}</p>
      </header>

      <dl class="facts">
        <div>
          <dt>Kontrakt</dt>
          <dd>{{ group.contract }}</dd>
        </div>
        <div>
          <dt>Ordning</dt>
          <dd>{{ group.ordering }}</dd>
        </div>
        <div>
          <dt>Kostnad</dt>
          <dd>{{ group.cost }}</dd>
        </div>
        <div>
          <dt>Välj den när</dt>
          <dd>{{ group.when }}</dd>
        </div>
      </dl>

      <figure class="figure">
        <StructureDiagram
          :kind="diagramOf(group)"
          :lang="activeLang ?? 'rust'"
          :label="group.label"
        />
        <figcaption class="hint">{{ diagramCaption(group) }}</figcaption>
      </figure>

      <div class="grid" :class="{ single: activeLang }">
        <div
          v-for="lang in visibleLangs"
          :key="lang"
          class="cell"
          :class="lang"
        >
          <span class="tag">{{ langs[lang].label }}</span>
          <p class="name">{{ group.cells[lang].name }}</p>
          <pre class="code">{{ group.cells[lang].create }}</pre>
          <p v-if="group.cells[lang].note" class="note">{{ group.cells[lang].note }}</p>
        </div>
      </div>
    </section>

    <footer class="foot">
      <p class="hint">
        Namn och garantier följer varje språks egen dokumentation:
        <code>std::collections</code> i Rust, Collections Framework i Java,
        språkspecifikationen och <code>container/*</code> i Go, samt
        MDN:s JavaScript-guide. Inbyggda strukturer som saknas i ett språk
        tillhandahålls oftast av ett tredjepartspaket.
      </p>
    </footer>
  </div>
</template>

<script setup lang="ts">
type Lang = 'rust' | 'java' | 'js' | 'go'

interface Cell {
  name: string
  create: string
  note?: string
}

interface Group {
  id: string
  label: string
  desc: string
  contract: string
  ordering: string
  cost: string
  when: string
  cells: Record<Lang, Cell>
}

const langs: Record<Lang, { label: string }> = {
  rust: { label: 'Rust' },
  java: { label: 'Java' },
  js: { label: 'JavaScript' },
  go: { label: 'Go' },
}

const langIds = Object.keys(langs) as Lang[]

const activeLang = ref<Lang | null>(null)

const visibleLangs = computed(() =>
  activeLang.value ? [activeLang.value] : langIds,
)

function toggle(lang: Lang) {
  activeLang.value = activeLang.value === lang ? null : lang
}

// Ett diagram per datastruktur. Språkfiltret byter variant, så det aldrig
// blir samma bild fyra gånger.
function diagramOf(group: Group) {
  return diagrams[group.id][activeLang.value ?? 'rust']
}

function diagramCaption(group: Group) {
  const lang = activeLang.value
  return lang
    ? `${langs[lang].label}: ${group.cells[lang].name}`
    : group.cells.rust.name
}

const diagrams: Record<string, Record<Lang, string>> = {
  list: { rust: 'array', java: 'array', js: 'array', go: 'array' },
  'linked-list': { rust: 'linked', java: 'linked', js: 'none', go: 'linked' },
  array: { rust: 'array', java: 'array', js: 'array', go: 'array' },
  map: { rust: 'map', java: 'map', js: 'map', go: 'map' },
  set: { rust: 'set', java: 'set', js: 'set', go: 'set' },
  queue: { rust: 'deque', java: 'deque', js: 'stack', go: 'channel' },
  heap: { rust: 'heap', java: 'heap', js: 'none', go: 'heap' },
  tree: { rust: 'tree', java: 'tree', js: 'none', go: 'none' },
  struct: { rust: 'struct', java: 'struct', js: 'struct', go: 'struct' },
  optional: { rust: 'result', java: 'option', js: 'option', go: 'result' },
  tuple: { rust: 'tuple', java: 'tuple', js: 'tuple', go: 'tuple' },
  reference: { rust: 'ownership', java: 'pointer', js: 'pointer', go: 'pointer' },
  concurrency: { rust: 'shared', java: 'shared', js: 'shared', go: 'shared' },
}

const groups: Group[] = [
  {
    id: 'list',
    label: 'List / sequence',
    desc: 'En ordnad samling element där varje element behåller sin plats.',
    contract:
      'add, get(i), remove(i), size. Dubbletter tillåtna, positionen bevaras.',
    ordering: 'Insättningsordning. Kan indexeras efter position.',
    cost: 'get O(1) · append O(1) amortiserat · infoga/ta bort i mitten O(n)',
    when: 'Standardvalet. De flesta program behöver en lista och inget annat.',
    cells: {
      rust: {
        name: 'Vec<T>',
        create: 'let mut v: Vec<i32> = vec![1, 2, 3];\nv.push(4);\nv.len();',
        note: 'Sammanhängande minne, ägs av dig, med en kapacitet som fördubblas.',
      },
      java: {
        name: 'List<E> → ArrayList<E>',
        create: 'List<Integer> l = new ArrayList<>();\nl.add(1);\nList.of(1, 2); // oföränderlig',
        note: 'List är gränssnittet, ArrayList standardimplementationen.',
      },
      js: {
        name: 'Array',
        create: 'const a = [1, 2, 3];\na.push(4);\na.length;',
        note: 'Gles och dynamisk: längden och innehållet kan skilja sig åt.',
      },
      go: {
        name: '[]T (slice)',
        create: 's := []int{1, 2, 3}\ns = append(s, 4)\nlen(s)',
        note: 'En slice är en beskrivning över en array; append kan kopiera den.',
      },
    },
  },
  {
    id: 'linked-list',
    label: 'Linked list',
    desc: 'Element i noder som pekar på nästa element.',
    contract: 'push/pop vid känd nod, iteration från huvudet. Ingen indexering.',
    ordering: 'Insättningsordning, nås endast genom iteration.',
    cost: 'infoga/ta bort vid känd nod O(1) · get(i) O(n)',
    when: 'Sällan. Använd en lista (array) om du inte måste stycka in i mitten.',
    cells: {
      rust: {
        name: 'LinkedList<T>',
        create: 'use std::collections::LinkedList;\nlet mut l = LinkedList::new();\nl.push_back(1);',
        note: 'Dubbelt länkad. Rusts std kallar den nisch: en Vec är oftast snabbare.',
      },
      java: {
        name: 'List<E> → LinkedList<E>',
        create: 'List<Integer> l = new LinkedList<>();\nl.addFirst(1);',
        note: 'Implementerar även Deque och Queue. Långsammare än ArrayList för det mesta.',
      },
      js: {
        name: '—',
        create: '// finns inte i språket\n// bygg en nodklass själv',
        note: 'Ingen inbyggd variant. Implementeras med objekt och klasser.',
      },
      go: {
        name: 'container/list.List',
        create: 'import "container/list"\nl := list.New()\nl.PushBack(1)',
        note: 'Dubbelt länkad, utanför språket självt i container-paketet.',
      },
    },
  },
  {
    id: 'array',
    label: 'Fixed-size array',
    desc: 'Ett block element vars längd ingår i typen.',
    contract: 'Endast indexering. Längden ändras aldrig.',
    ordering: 'Indexerad, sammanhängande i minnet.',
    cost: 'get O(1) · ingen infogning eller borttagning',
    when: 'Storleken är känd vid kompilering, eller du vill ha en rå buffert.',
    cells: {
      rust: {
        name: '[T; N]',
        create: 'let a: [i32; 3] = [1, 2, 3];\nlet b = [0u8; 1024];',
        note: 'En slice &[T] är vyn på en array utan fast längd.',
      },
      java: {
        name: 'T[]',
        create: 'int[] a = {1, 2, 3};\nint[] b = new int[3];',
        note: 'Längden är bestämd vid skapandet, innehållet är det inte.',
      },
      js: {
        name: 'TypedArray',
        create: 'const a = new Int32Array(3);\nconst buf = new ArrayBuffer(8);',
        note: 'En vanlig Array har variabel längd. TypedArray har fast längd och rådata.',
      },
      go: {
        name: '[N]T',
        create: 'var a [3]int\nb := [3]int{1, 2, 3}',
        note: 'Skickas fortfarande som slice: f(a[:]) när längden måste variera.',
      },
    },
  },
  {
    id: 'map',
    label: 'Map / dictionary',
    desc: 'Kopplingar mellan unika nycklar och värden.',
    contract: 'put(k, v), get(k), remove(k), size. Varje nyckel mappar till ett värde.',
    ordering:
      'Beror på implementationen: hash (godtycklig), träd (sorterad) eller insättningsordning.',
    cost: 'get/put O(1) i snitt för hashmappar · O(log n) för trädmappar',
    when: 'Du slår upp saker efter nyckel. Den vanligaste strukturen efter listan.',
    cells: {
      rust: {
        name: 'HashMap<K, V> / BTreeMap<K, V>',
        create: 'use std::collections::HashMap;\nlet mut m: HashMap<&str, i32> = HashMap::new();\nm.insert("a", 1);\n// BTreeMap = sorterad',
        note: 'En HashSet är en HashMap där värdet är ().',
      },
      java: {
        name: 'Map<K, V> → HashMap',
        create: 'Map<String, Integer> m = new HashMap<>();\nm.put("a", 1);\n// TreeMap = sorterad, LinkedHashMap = insättningsordning',
        note: 'Gränssnittet Map har fyra standardimplementationer.',
      },
      js: {
        name: 'Map / Object',
        create: "const m = new Map();\nm.set('a', 1);\nm.get('a');",
        note: 'Map itererar i insättningsordning. Använd ett Object när formen är känd från början.',
      },
      go: {
        name: 'map[K]V',
        create: 'm := map[string]int{}\nm["a"] = 1\nv, ok := m["a"]',
        note: 'Iterationsordningen är inte specificerad. Go saknar sorterad map i standardbiblioteket.',
      },
    },
  },
  {
    id: 'set',
    label: 'Set',
    desc: 'En samling unika element.',
    contract: 'add, has, remove, size. Dubbletter avvisas.',
    ordering:
      'Beror på implementationen: hash (godtycklig), träd (sorterad) eller insättningsordning.',
    cost: 'add/has O(1) i snitt för hashmängder · O(log n) för trädmängder',
    when: 'Du behöver bara komma ihåg om något har setts.',
    cells: {
      rust: {
        name: 'HashSet<T> / BTreeSet<T>',
        create: 'use std::collections::HashSet;\nlet mut s: HashSet<i32> = HashSet::new();\ns.insert(1);\n// BTreeSet = sorterad',
        note: 'Mängdvarianten av varje karta.',
      },
      java: {
        name: 'Set<E> → HashSet',
        create: 'Set<Integer> s = new HashSet<>();\ns.add(1);\n// TreeSet = sorterad, LinkedHashSet = insättningsordning',
        note: 'En Set är en Collection utan dubbletter.',
      },
      js: {
        name: 'Set / WeakSet',
        create: 'const s = new Set();\ns.add(1);\ns.has(1);',
        note: 'WeakSet håller objektnycklar svagt och kan inte enumereras.',
      },
      go: {
        name: 'map[T]struct{}',
        create: 's := map[string]struct{}{}\ns["a"] = struct{}{}\n_, ok := s["a"]',
        note: 'Ingen egen typ – en map utan värden används som mängd.',
      },
    },
  },
  {
    id: 'queue',
    label: 'Queue / deque / stack',
    desc: 'Samlingar där element läggs till och tas bort i ändarna.',
    contract: 'enqueue, dequeue (FIFO), push, pop (LIFO), och båda ändarna för en deque.',
    ordering: 'FIFO, LIFO eller båda, beroende på strukturen.',
    cost: 'lägga till/ta bort i ändarna O(1)',
    when: 'Arbete ska hanteras i ordning, eller det senaste ska ut först.',
    cells: {
      rust: {
        name: 'VecDeque<T>',
        create: 'use std::collections::VecDeque;\nlet mut q: VecDeque<i32> = VecDeque::new();\nq.push_back(1);\nq.push_front(0);\nq.pop_front();',
        note: 'VecDeque fungerar som både kö och stack; en Vec är oftast snabbare.',
      },
      java: {
        name: 'Deque<E> → ArrayDeque<E>',
        create: 'Deque<Integer> q = new ArrayDeque<>();\nq.addLast(1);\nq.addFirst(0);\nq.poll();',
        note: 'ArrayDeque ersätter de gamla Stack och Vector, som bör undvikas.',
      },
      js: {
        name: '— (arraymetoder)',
        create: 'const q = [];\nq.push(x);       // kö: push + shift\nconst s = [];\ns.push(x); s.pop(); // stack',
        note: 'Ingen deque-typ. shift() är O(n) – använd en indexpekare för köer.',
      },
      go: {
        name: 'chan T / container/list.List',
        create: 'ch := make(chan int, 10)\nch <- 1        // kö\nv := <-ch',
        note: "Kanaler är GOs naturliga kö. container/list fungerar som en deque.",
      },
    },
  },
  {
    id: 'heap',
    label: 'Priority queue (heap)',
    desc: 'En samling där nästa element att hantera alltid är det viktigaste.',
    contract: 'push, pop (toppen), peek. Ordning efter prioritet, inte efter insättning.',
    ordering: 'Delvis ordning: bara toppen är garanterat extrem.',
    cost: 'push O(log n) · pop O(log n) · peek O(1)',
    when: 'Elementen har prioritet och det mest brådskande ska ut först.',
    cells: {
      rust: {
        name: 'BinaryHeap<T>',
        create: 'use std::collections::BinaryHeap;\nlet mut h: BinaryHeap<i32> = BinaryHeap::new();\nh.push(3);\nh.pop(); // största',
        note: 'En max-heap – vänd ordningen för att få en min-heap.',
      },
      java: {
        name: 'PriorityQueue<E>',
        create: 'Queue<Integer> q = new PriorityQueue<>();\nq.add(3);\nq.poll(); // minsta',
        note: 'Sorterar enligt naturlig ordning eller en angiven comparator.',
      },
      js: {
        name: '— (sortera en array)',
        create: 'const a = [3, 1, 2];\na.sort((x, y) => x - y);\nconst min = a.shift();',
        note: 'Inget inbyggt. Sortera och ta första elementet, eller skriv din egen heap.',
      },
      go: {
        name: 'container/heap',
        create: 'import "container/heap"\nh := &IntHeap{}\nheap.Init(h)\nheap.Push(h, 3)',
        note: 'Kräver att typen implementerar heap.Interface.',
      },
    },
  },
  {
    id: 'tree',
    label: 'Sorted map / ordered set',
    desc: 'En trädbaserad karta eller mängd som håller sina nycklar i ordning.',
    contract: 'Alla karta- eller mängdoperationer, plus intervallsökning och min/max.',
    ordering: 'Sorterad efter nyckel och navigerbar i intervall.',
    cost: 'get/put O(log n) · intervall med k poster O(k + log n)',
    when: 'Du behöver sorterad iteration, intervall eller minsta/största nyckeln.',
    cells: {
      rust: {
        name: 'BTreeMap<K, V> / BTreeSet<T>',
        create: 'use std::collections::BTreeMap;\nlet mut m: BTreeMap<&str, i32> = BTreeMap::new();\nm.insert("a", 1);',
        note: 'Ett B-träd, inte ett binärt träd – bra cachebeteende för stora mappar.',
      },
      java: {
        name: 'SortedMap → TreeMap',
        create: 'Map<String, Integer> m = new TreeMap<>();\nm.put("a", 1);',
        note: 'Rödsvart träd. NavigableMap ger floor, ceiling och interval.',
      },
      js: {
        name: '—',
        create: '// ingen inbyggd träd\n// tredjepart: npm i avl',
        note: 'För de flesta behov räcker en sorterad array + binärsökning.',
      },
      go: {
        name: '— (sorterad slice)',
        create: '// ingen inbyggd träd\ns := []int{1, 2, 3}\nsort.SearchInts(s, 2)',
        note: 'En sorterad slice + sort.Search ger samma effekt i praktiken.',
      },
    },
  },
  {
    id: 'struct',
    label: 'Record / struct',
    desc: 'En fast uppsättning namngivna fält samlade i ett värde.',
    contract: 'Åtkomst per fältnamn. Fälten är kända vid kompilering.',
    ordering: 'Ej tillämpligt – det är ett värde, inte en samling.',
    cost: 'fältåtkomst O(1)',
    when: 'Datan har en fast form: en punkt, en användare, en förfrågan.',
    cells: {
      rust: {
        name: 'struct',
        create: 'struct Point { x: f64, y: f64 }\nlet p = Point { x: 1.0, y: 2.0 };',
        note: 'Fält kan vara publika eller privata; struktar kan implementera traits.',
      },
      java: {
        name: 'record / class',
        create: 'record Point(int x, int y) {}\nvar p = new Point(1, 2);',
        note: 'En record ger värdeslikhet och accessorer gratis.',
      },
      js: {
        name: 'object / class',
        create: 'const p = { x: 1, y: 2 };\nclass Point { constructor(x, y) { … } }',
        note: 'Formen kontrolleras inte; fält kan läggas till när som helst.',
      },
      go: {
        name: 'struct',
        create: 'type Point struct {\n\tX, Y int\n}\np := Point{X: 1, Y: 2}',
        note: 'Nollvärdet går att använda utan initiering.',
      },
    },
  },
  {
    id: 'optional',
    label: 'Optional / error',
    desc: 'Hur språket uttrycker att ett värde kan saknas eller ha misslyckats.',
    contract: 'Antingen ett värde eller en frånvaro. Fel är en del av typen, inte en olycka.',
    ordering: 'Ej tillämpligt.',
    cost: 'O(1) – kontrollen är ett mönsteranpassningsfall, inte en uppslagning.',
    when: 'Alltid. Ett saknat värde är ett normalt fall, inte ett undantag.',
    cells: {
      rust: {
        name: 'Option<T> / Result<T, E>',
        create: 'let o: Option<i32> = Some(1); // eller None\nlet r: Result<i32, String> = Ok(1); // eller Err("…".into())',
        note: 'Går inte att kompilera om felet ignoreras – typen tvingar dig att hantera det.',
      },
      java: {
        name: 'Optional<T> / exceptions',
        create: 'Optional<Integer> o = Optional.ofNullable(v);\nthrow new IllegalStateException("…");',
        note: 'Optional är främst en returtyp; fel kastas som exceptions.',
      },
      js: {
        name: 'undefined / null',
        create: 'const o = v ?? null;   // sammanslaget värde\nconst x = o?.value;  // optional chaining',
        note: 'Ingen typ hindrar null – felet uppstår vid körning.',
      },
      go: {
        name: '(v, ok) / error',
        create: 'v, ok := m["a"]\nif err != nil { return err }',
        note: 'Go returnerar oftast två värden i stället för att kasta.',
      },
    },
  },
  {
    id: 'tuple',
    label: 'Pair / tuple',
    desc: 'Två eller flera värden som bärs tillsammans utan egen typ.',
    contract: 'Åtkomst efter position. Inga fältnamn, ingen egen typ.',
    ordering: 'Ej tillämpligt.',
    cost: 'O(1)',
    when: 'Betydelsen är uppenbar från sammanhanget, eller värdena bara vidarebefordras.',
    cells: {
      rust: {
        name: '(A, B)',
        create: 'let t: (i32, String) = (1, "a");\nlet (a, b) = t;',
        note: 'Tupler kan packas upp direkt i en let.',
      },
      java: {
        name: 'record Pair<A, B> / Map.Entry',
        create: 'record Pair<A, B>(A a, B b) {}\nMap.Entry<K, V> e = …;',
        note: 'Java saknar tupeltyp – en record eller Map.Entry används i stället.',
      },
      js: {
        name: 'Array / object',
        create: 'const t = [1, "a"];\nconst o = { a: 1, b: "a" };',
        note: 'En array håller positionellt, ett objekt håller per namn.',
      },
      go: {
        name: 'struct / flera returvärden',
        create: 'type Pair struct{ A, B int }\na, b := two() // flera returvärden',
        note: 'Flera returvärden är idiomatiskt i Go.',
      },
    },
  },
  {
    id: 'reference',
    label: 'Reference / ownership',
    desc: 'Hur språket binder värden till minnet och bestämmer vem som får ändra dem.',
    contract: 'Vem äger värdet, vem får mutera det och när det frigörs.',
    ordering: 'Ej tillämpligt.',
    cost: 'O(1) – en referens har pekarens storlek.',
    when: 'När ett värde delas mellan programdelar.',
    cells: {
      rust: {
        name: '&T, &mut T, Box<T>, Rc/Arc<T>',
        create: 'let r: &i32 = &x;      // lån\nlet b: Box<i32> = Box::new(x); // heap\nlet a: Arc<i32> = Arc::new(x); // delad ägande',
        note: "Rusts äganderegler: en ägare, alla andra lånar.",
      },
      java: {
        name: 'objektreferens, final',
        create: 'final List<String> l = new ArrayList<>();\n// inga pekare, ingen manuell ägande',
        note: 'Alla objekt lever på heapen och samlas in av runtime.',
      },
      js: {
        name: 'objektreferens',
        create: 'const o = { a: 1 };\nconst p = o;      // samma objekt\nconst q = { ...o };   // kopia',
        note: 'Att tilldela ett objekt kopierar referensen, inte objektet.',
      },
      go: {
        name: '*T, &T',
        create: 'p := &x      // adress\nq := *p     // värde\n// kopiera: copy(dst, src)',
        note: 'En pekare är explicit; en slice-header pekar på sin array.',
      },
    },
  },
  {
    id: 'concurrency',
    label: 'Concurrent / shared state',
    desc: 'Strukturer för att dela tillstånd mellan goroutiner eller trådar.',
    contract: 'Säker åtkomst från flera trådar samtidigt, med definierad semantik.',
    ordering: 'Ej tillämpligt.',
    cost: 'lås O(1) utan konkurrens · atomiska operationer är konstanta men konkurrerande',
    when: 'Tillståndet rörs av mer än en tråd.',
    cells: {
      rust: {
        name: 'Arc<Mutex<T>>, RwLock<T>',
        create: 'use std::sync::{Arc, Mutex};\nlet m = Arc::new(Mutex::new(0));\n*m.lock().unwrap() += 1;',
        note: 'Arc delar, Mutex skyddar. Send och Sync avgör vad som får korsa trådar.',
      },
      java: {
        name: 'ConcurrentHashMap, AtomicInteger',
        create: 'Map<K, V> m = new ConcurrentHashMap<>();\nAtomicInteger n = new AtomicInteger();\nn.incrementAndGet();',
        note: 'Hela Collections Framework är osynkroniserat som standard.',
      },
      js: {
        name: 'Atomics, SharedArrayBuffer',
        create: 'await Promise.all([a, b]);\nAtomics.add(i32, shared, 0, 1);',
        note: 'JavaScript kör normalt på en tråd – delning sker via workers.',
      },
      go: {
        name: 'sync.Mutex, sync.Map, WaitGroup',
        create: 'var mu sync.Mutex\nmu.Lock()\ndefer mu.Unlock()\nvar wg sync.WaitGroup',
        note: 'Kanaler är oftast det enklaste sättet att lämna över data.',
      },
    },
  },
]
</script>

<style scoped>
/* ============================================================
   A3 · Folio – samma tokens som startsidan.
   ============================================================ */

.page {
  --bg: #121513;
  --panel: #1a1e1b;
  --panel-2: #212722;
  --text: #f0efe9;
  --text-dim: #99a096;
  --accent: #c97f5a;
  --accent-soft: #e2a582;
  --line: #2a312b;
  --line-strong: #3a423b;
  --sage: #8fae86;
  --radius: 4px;
  --ease: cubic-bezier(0.2, 0, 0, 1);
  --serif: Georgia, 'Iowan Old Style', 'Times New Roman', serif;
  --sans: system-ui, -apple-system, 'Segoe UI', sans-serif;
  --mono: ui-monospace, 'SF Mono', Menlo, monospace;

  min-height: 100vh;
  background: var(--bg);
  color: var(--text);
  font-family: var(--sans);
  font-size: 15px;
  line-height: 1.55;
  padding: 2.4rem 1.6rem 5rem;
}

:global(body) {
  margin: 0;
  background: #121513;
  color-scheme: dark;
}

.header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 1rem;
  max-width: 1240px;
  margin: 0 auto 1.2rem;
  padding-bottom: 1.2rem;
  border-bottom: 1px solid var(--line);
}

h1 {
  margin: 0;
  font-family: var(--serif);
  font-size: 2.4rem;
  font-weight: 400;
  letter-spacing: -0.015em;
}

h2 {
  font-family: var(--mono);
  font-size: 0.66rem;
  font-weight: 500;
  letter-spacing: 0.14em;
  text-transform: uppercase;
  color: var(--text-dim);
  margin: 0 0 0.2rem;
}

.subtitle {
  margin: 0.3rem 0 0;
  color: var(--text-dim);
  font-size: 0.9rem;
}

.back {
  font-family: var(--mono);
  font-size: 0.68rem;
  letter-spacing: 0.08em;
  color: var(--text-dim);
  border: 1px solid var(--line-strong);
  border-radius: 999px;
  padding: 0.35rem 0.8rem;
  text-decoration: none;
  white-space: nowrap;
  transition: color 120ms var(--ease), border-color 120ms var(--ease);
}

.back:hover {
  color: var(--accent-soft);
  border-color: var(--accent);
}

/* ---------- Kort och inträde ---------- */
.card {
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: var(--radius);
  padding: 1.1rem 1.2rem;
  max-width: 1240px;
  margin: 0 auto 1rem;
  opacity: 0;
  transform: translateY(8px);
  animation: rise 300ms var(--ease) both;
  animation-delay: calc(var(--i, 0) * 40ms);
}

@keyframes rise {
  from {
    opacity: 0;
    transform: translateY(8px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.hint {
  color: var(--text-dim);
  font-size: 0.86rem;
  margin: 0;
}

.hint code,
.facts code {
  font-family: var(--mono);
  font-size: 0.8rem;
  background: var(--panel-2);
  border: 1px solid var(--line);
  padding: 0.05rem 0.3rem;
  border-radius: 3px;
}

/* ---------- Principer ---------- */
.principles {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
  gap: 1px;
  background: var(--line);
  border: 1px solid var(--line);
}

.principle {
  background: var(--panel);
  padding: 0.85rem 0.9rem;
}

.principle p {
  margin: 0.35rem 0 0;
  font-size: 0.86rem;
  color: var(--text-dim);
}

.principle strong {
  color: var(--text);
  font-weight: 600;
}

.principle em {
  font-style: normal;
  color: var(--accent-soft);
}

.tag {
  font-family: var(--mono);
  font-size: 0.58rem;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: var(--text-dim);
}

/* ---------- Matris ---------- */
.table-wrap {
  overflow-x: auto;
  scrollbar-width: thin;
  scrollbar-color: var(--line-strong) transparent;
}

.matrix {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.84rem;
  min-width: 720px;
}

.matrix th,
.matrix td {
  border: 1px solid var(--line);
  padding: 0.45rem 0.6rem;
  text-align: left;
  vertical-align: top;
}

.matrix thead th {
  background: var(--panel-2);
  font-family: var(--mono);
  font-size: 0.62rem;
  letter-spacing: 0.1em;
  text-transform: uppercase;
  color: var(--text-dim);
  font-weight: 500;
}

.matrix thead th.rust {
  color: var(--accent-soft);
}

.matrix thead th.java {
  color: var(--sage);
}

.matrix tbody th {
  font-family: var(--serif);
  font-weight: 400;
  color: var(--text);
  background: var(--panel);
  white-space: nowrap;
}

.matrix td {
  font-family: var(--mono);
  font-size: 0.76rem;
  color: var(--text);
}

.matrix td.missing {
  color: var(--line-strong);
}

/* ---------- Filter ---------- */
.filters {
  display: flex;
  flex-wrap: wrap;
  gap: 0.35rem;
  max-width: 1240px;
  margin: 0 auto 1.4rem;
}

.filter {
  background: var(--panel-2);
  border: 1px solid var(--line);
  color: var(--text-dim);
  border-radius: 999px;
  padding: 0.3rem 0.85rem;
  font-family: var(--mono);
  font-size: 0.68rem;
  letter-spacing: 0.08em;
  cursor: pointer;
  transition: color 120ms var(--ease), border-color 120ms var(--ease),
    background-color 120ms var(--ease);
}

.filter:hover {
  color: var(--text);
}

.filter.active {
  color: var(--accent-soft);
  border-color: var(--accent);
  background: rgba(201, 127, 90, 0.1);
}

.filter.clear {
  background: none;
}

/* ---------- Fakta om konceptet ---------- */
.group-head {
  margin-bottom: 0.8rem;
}

.facts {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
  gap: 1px;
  background: var(--line);
  border: 1px solid var(--line);
  margin: 0 0 0.9rem;
}

.facts > div {
  background: var(--panel);
  padding: 0.6rem 0.7rem;
}

.facts dt {
  font-family: var(--mono);
  font-size: 0.58rem;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: var(--text-dim);
}

.facts dd {
  margin: 0.25rem 0 0;
  font-size: 0.85rem;
  color: var(--text);
}

/* ---------- Rutnät ---------- */
.figure {
  margin: 0 0 0.9rem;
  display: flex;
  align-items: center;
  gap: 1rem;
  flex-wrap: wrap;
}

.figure :deep(.diagram) {
  max-width: 300px;
  flex: 0 0 auto;
}

.figure figcaption {
  flex: 1 1 220px;
  min-width: 0;
}

.grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 1px;
  background: var(--line);
  border: 1px solid var(--line);
}

.grid.single {
  grid-template-columns: 1fr;
}

@media (max-width: 900px) {
  .grid {
    grid-template-columns: repeat(2, 1fr);
  }
}

@media (max-width: 560px) {
  .grid {
    grid-template-columns: 1fr;
  }

  .page {
    padding: 1.6rem 1rem 4rem;
  }
}

.cell {
  background: var(--panel);
  padding: 0.8rem 0.85rem;
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  min-width: 0;
}

.cell.rust .tag {
  color: var(--accent-soft);
}

.cell.java .tag {
  color: var(--sage);
}

.name {
  margin: 0;
  font-family: var(--serif);
  font-size: 1.05rem;
  color: var(--text);
}

.code {
  margin: 0;
  background: var(--bg);
  border: 1px solid var(--line);
  border-left: 2px solid var(--line-strong);
  border-radius: var(--radius);
  padding: 0.6rem 0.7rem;
  font-family: var(--mono);
  font-size: 0.74rem;
  line-height: 1.5;
  color: var(--text);
  overflow-x: auto;
  white-space: pre;
}

.cell.rust .code {
  border-left-color: var(--accent);
}

.cell.java .code {
  border-left-color: var(--sage);
}

.note {
  margin: 0;
  font-size: 0.78rem;
  color: var(--text-dim);
}

.foot {
  max-width: 1240px;
  margin: 1.6rem auto 0;
}

:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 2px;
}

@media (prefers-reduced-motion: reduce) {
  .card {
    animation-duration: 0.01ms !important;
    animation-delay: 0ms !important;
  }

  .filter,
  .back {
    transition: none;
  }
}
</style>
