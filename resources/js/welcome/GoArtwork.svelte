<script module lang="ts">
  const WIDTH = 400
  const HEIGHT = 330

  const LANES = [59, 95, 131, 167, 203, 239, 275]

  const FAN = { lane: 2, fork: 160, join: 280, end: 310 }
  const CHILD = { from: FAN.fork + 12, run: 16 }

  const BAR = 10
  const DEPTH: [number, number] = [5, -4]

  const SPEED = 44
  const EASE_IN = 0.45
  const EASE_OUT = 0.28

  type Tone = "white" | "red"
  type Bar = { lane: number; from: number; to: number; tone: Tone }
  type Wait = { lane: number; from: number; to: number; tone: Tone; isDashed?: boolean }
  type Faces = { top: string; front: string; side: string; groove: string }

  function seeded(seed: number) {
    return () => {
      seed = (seed * 16807) % 2147483647

      return (seed - 1) / 2147483646
    }
  }

  function layTile(): { bars: Bar[]; waits: Wait[] } {
    const random = seeded(7)
    const between = (min: number, max: number) => Math.round(min + random() * (max - min))
    const bars: Bar[] = []
    const waits: Wait[] = []

    LANES.forEach((_, lane) => {
      const isFanLane = lane >= FAN.lane && lane <= FAN.lane + 3
      let x = between(4, 40)

      while (x < WIDTH - 60) {
        const run = between(18, 40)
        const wait = between(26, 64)
        const tail = between(10, 24)
        const end = x + run + wait + tail

        if (end > WIDTH - 12) break
        if (isFanLane && end > FAN.fork - 20 && x < FAN.end + 16) {
          x = FAN.end + 16
          continue
        }

        bars.push({ lane, from: x, to: x + run, tone: "white" }, { lane, from: x + run + wait, to: end, tone: "white" })
        waits.push({ lane, from: x + run, to: x + run + wait, tone: "white" })
        x = end + between(10, 26)
      }
    })

    bars.push(
      { lane: FAN.lane, from: FAN.fork - 30, to: FAN.fork, tone: "red" },
      { lane: FAN.lane, from: FAN.join, to: FAN.end, tone: "red" },
    )
    waits.push({ lane: FAN.lane, from: FAN.fork, to: FAN.join, tone: "red", isDashed: true })
    ;[
      { lane: FAN.lane + 1, wait: 226, end: 248 },
      { lane: FAN.lane + 2, wait: 246, end: 266 },
      { lane: FAN.lane + 3, wait: 208, end: 230 },
    ].forEach(({ lane, wait, end }) => {
      bars.push(
        { lane, from: CHILD.from, to: CHILD.from + CHILD.run, tone: "red" },
        { lane, from: wait, to: end, tone: "red" },
      )
      waits.push({ lane, from: CHILD.from + CHILD.run, to: wait, tone: "red" })
    })

    return { bars, waits }
  }

  function shade(hex: string, factor: number): string {
    const value = Number.parseInt(hex.slice(1), 16)
    const channel = (shift: number) => Math.round(Math.min(255, ((value >> shift) & 255) * factor))

    return `#${[16, 8, 0].map((shift) => channel(shift).toString(16).padStart(2, "0")).join("")}`
  }

  function mix(from: string, to: string, amount: number): string {
    const channels = (hex: string) => [1, 3, 5].map((index) => Number.parseInt(hex.slice(index, index + 2), 16))
    const [a, b] = [channels(from), channels(to)]

    return `#${a
      .map((value, index) =>
        Math.round(value + (b[index] - value) * amount)
          .toString(16)
          .padStart(2, "0"),
      )
      .join("")}`
  }

  const points = (...corners: [number, number][]) => corners.map(([x, y]) => `${x},${y}`).join(" ")

  const TILE = layTile()

  const LINE = { color: "#ffffff", minor: 0.11, major: 0.2 }
  const LIFT = DEPTH[1] / 2
  const LANE_STEP = LANES[1] - LANES[0]
  const DIVIDERS = [...LANES.map((y) => y - LANE_STEP / 2 + LIFT), LANES[LANES.length - 1] + LANE_STEP / 2 + LIFT]

  const GO_FIELD = "#80874f"

  const PALETTE: { field: string; faces: Record<Tone, Faces> } = {
    field: GO_FIELD,
    faces: {
      white: {
        top: shade(GO_FIELD, 0.88),
        front: shade(GO_FIELD, 0.54),
        side: shade(GO_FIELD, 0.35),
        groove: shade(GO_FIELD, 0.43),
      },
      red: { top: "#ffffff", front: "#f4f4e6", side: "#b8b98a", groove: "#e4e3c8" },
    },
  }

  const TONES = Object.keys(PALETTE.faces) as Tone[]
  const FRONT_GRADIENTS = TONES.map((tone) => {
    const { top, front, side } = PALETTE.faces[tone]
    return {
      tone,
      start: mix(front, top, 0.35),
      end: mix(front, side, 0.45),
    }
  })

  const PARENT_Y = LANES[FAN.lane]
  const FORK_X = CHILD.from + (CHILD.run + DEPTH[0]) / 2
  const TILE_OFFSETS = [-WIDTH, 0, WIDTH, WIDTH * 2]

  const SLABS = TILE.bars.map((bar) => {
    const [dx, dy] = DEPTH
    const top = LANES[bar.lane] - BAR / 2
    const bottom = top + BAR
    const faces = PALETTE.faces[bar.tone]

    return {
      tone: bar.tone,
      from: bar.from,
      top,
      width: bar.to - bar.from,
      faces,
      sidePoints: points([bar.to, top], [bar.to + dx, top + dy], [bar.to + dx, bottom + dy], [bar.to, bottom]),
      topPoints: points([bar.from, top], [bar.from + dx, top + dy], [bar.to + dx, top + dy], [bar.to, top]),
      highlightPoints: points([bar.from, top], [bar.to, top], [bar.to + dx, top + dy]),
      highlightStroke: mix(faces.top, "#ffffff", 0.6),
    }
  })
</script>

<script lang="ts">
  const id = $props.id()
  const grain = `${id}-grain`
  const shades = `${id}-front`
  const noise = `${id}-noise`

  function hoverScroll(element: SVGGElement) {
    const card = element.closest(".group")
    if (!card || window.matchMedia("(prefers-reduced-motion: reduce)").matches) return

    let isHovered = false
    let velocity = 0
    let offset = 0
    let frame = 0
    let last = 0

    const tick = (now: number) => {
      const seconds = last ? Math.min((now - last) / 1000, 0.05) : 0
      last = now

      const target = isHovered ? SPEED : 0
      const ease = isHovered ? EASE_IN : EASE_OUT
      velocity += (target - velocity) * (1 - Math.exp(-seconds / ease))
      offset = (offset + velocity * seconds) % WIDTH
      element.setAttribute("transform", `translate(${-offset} 0)`)

      if (!isHovered && velocity < 0.5) {
        frame = 0
        return
      }
      frame = requestAnimationFrame(tick)
    }

    const start = () => {
      if (frame) return
      last = 0
      frame = requestAnimationFrame(tick)
    }
    const enter = () => {
      isHovered = true
      start()
    }
    const leave = () => {
      isHovered = false
    }

    card.addEventListener("pointerenter", enter)
    card.addEventListener("pointerleave", leave)

    return {
      destroy() {
        cancelAnimationFrame(frame)
        card.removeEventListener("pointerenter", enter)
        card.removeEventListener("pointerleave", leave)
      },
    }
  }
</script>

<div class="absolute inset-0 overflow-hidden" style:background-color={PALETTE.field}>
  <div
    class="pointer-events-none absolute inset-0 bg-[radial-gradient(ellipse_at_52%_46%,rgba(255,255,245,0.09)_0%,rgba(36,40,18,0.22)_100%)]"
  ></div>
  <svg
    xmlns="http://www.w3.org/2000/svg"
    aria-hidden="true"
    class="pointer-events-none absolute inset-0 z-10 overflow-hidden mix-blend-overlay"
    width="100%"
    height="100%"
    preserveAspectRatio="none"
    style="opacity: 0.75"
  >
    <defs>
      <filter id={noise}>
        <feTurbulence type="turbulence" baseFrequency={1} numOctaves={1} stitchTiles="stitch" />
        <feColorMatrix type="matrix" values="0 0 0 0 0  0 0 0 0 0  0 0 0 0 0  0 0 0 0.8 0" />
      </filter>
    </defs>
    <rect width="100%" height="100%" filter={`url(#${noise})`} />
  </svg>
  <svg
    aria-hidden="true"
    viewBox={`0 0 ${WIDTH} ${HEIGHT}`}
    preserveAspectRatio="xMidYMid meet"
    class="absolute inset-y-0 left-1/2 aspect-[400/330] h-full -translate-x-1/2 overflow-visible"
  >
    <defs>
      <filter id={grain} x="0" y="0" width="100%" height="100%" color-interpolation-filters="sRGB">
        <feTurbulence type="fractalNoise" baseFrequency="0.9" numOctaves={2} stitchTiles="stitch" result="turbulence" />
        <feColorMatrix
          in="turbulence"
          type="matrix"
          values="0.33 0.33 0.33 0 0  0.33 0.33 0.33 0 0  0.33 0.33 0.33 0 0  0 0 0 0 1"
          result="noise"
        />
        <feComposite
          in="SourceGraphic"
          in2="noise"
          operator="arithmetic"
          k1={0}
          k2={1}
          k3={0.6}
          k4={-0.3}
          result="speckled"
        />
        <feComposite in="speckled" in2="SourceGraphic" operator="in" />
      </filter>
      {#each FRONT_GRADIENTS as gradient (gradient.tone)}
        <linearGradient id={`${shades}-${gradient.tone}`} x1="0" y1="0" x2="0" y2="1">
          <stop offset="0" stop-color={gradient.start} />
          <stop offset="1" stop-color={gradient.end} />
        </linearGradient>
      {/each}
    </defs>
    <g use:hoverScroll>
      {#each TILE_OFFSETS as offset (offset)}
        <g transform={`translate(${offset} 0)`}>
          <g>
            {#each DIVIDERS as y, index (y)}
              <line
                x1={0}
                x2={WIDTH}
                y1={y}
                y2={y}
                stroke={LINE.color}
                stroke-opacity={index === 0 || index === DIVIDERS.length - 1 ? LINE.major : LINE.minor}
                stroke-width={1}
                vector-effect="non-scaling-stroke"
              />
            {/each}
          </g>

          {#each TILE.waits as wait, index (index)}
            <line
              x1={wait.from}
              x2={wait.to}
              y1={LANES[wait.lane]}
              y2={LANES[wait.lane]}
              stroke={PALETTE.faces[wait.tone].groove}
              stroke-width={1.25}
              stroke-dasharray={wait.isDashed ? "3 2" : undefined}
            />
          {/each}

          <line
            x1={FORK_X}
            x2={FORK_X}
            y1={PARENT_Y}
            y2={LANES[FAN.lane + 3]}
            stroke={PALETTE.faces.red.groove}
            stroke-width={1.5}
            stroke-dasharray="2 2"
          />

          {#each SLABS as slab, index (index)}
            <g filter={`url(#${grain})`}>
              <polygon points={slab.sidePoints} fill={slab.faces.side} />
              <polygon points={slab.topPoints} fill={slab.faces.top} />
              <rect x={slab.from} y={slab.top} width={slab.width} height={BAR} fill={`url(#${shades}-${slab.tone})`} />
            </g>
            <polyline
              points={slab.highlightPoints}
              fill="none"
              stroke={slab.highlightStroke}
              stroke-opacity={0.5}
              stroke-width={0.75}
              stroke-linejoin="round"
              stroke-linecap="round"
            />
          {/each}
        </g>
      {/each}
    </g>
  </svg>
</div>
