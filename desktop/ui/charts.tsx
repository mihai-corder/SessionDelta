import { useState, useRef, useId } from 'react'
import { Clock3, ChevronRight, Files, GitFork, Info } from 'lucide-react'
import { Data, fmt, GiB, MiB, metrics, stamp, windowStats } from './model'

type XY = [number, number]
function curve(points: XY[]) {
  return points
    .map(([x, y], i) => {
      if (i === 0) return 'M' + x + ' ' + y
      const [px, py] = points[i - 1],
        mid = (x + px) / 2
      return 'C' + mid + ' ' + py + ' ' + mid + ' ' + y + ' ' + x + ' ' + y
    })
    .join(' ')
}
export function Spark({ values }: { values: number[] }) {
  const min = Math.min(...values),
    max = Math.max(...values)
  if (values.length < 2) return <span className="empty-spark">—</span>
  const points: XY[] = values.map((v, i) => [
    (i * 92) / (values.length - 1),
    max > min ? 23 - (20 * (v - min)) / (max - min) : 13,
  ])
  return (
    <svg className="spark" viewBox="0 0 94 26" aria-hidden>
      <path
        d={curve(points)}
        fill="none"
        stroke={max === min ? '#c2cdd3' : '#059d81'}
        strokeWidth="1.9"
        strokeLinecap="round"
      />
    </svg>
  )
}
export function Chart({ data }: { data: Data }) {
  const [hover, setHover] = useState<number | null>(null),
    [series, setSeries] = useState(0)
  const h = data.history,
    first = h[0],
    r = data.report
  const id = useId().replaceAll(':', '')
  const net = windowStats(data)
  const anyGap = r.status === 'gap'
  const s1 = h.map((p) => p.sessions - first.sessions),
    s2 = h.map((p) => p.shared - first.shared)
  const values = [0, ...(series !== 2 ? s1 : []), ...(series !== 1 ? s2 : [])]
  const max = Math.max(...values),
    min = Math.min(...values)
  const range = max - min || 4 * MiB
  const unit = range >= GiB ? GiB : range >= MiB ? MiB : range >= 1024 ? 1024 : 1
  const suffix = unit === GiB ? 'GiB' : unit === MiB ? 'MiB' : unit === 1024 ? 'KiB' : 'B'
  const step =
    range > 4 * unit && range < 4.01 * unit
      ? range / 4
      : (Math.ceil((range / unit / 4) * 10) / 10) * unit
  const bottom = Math.floor(min / step) * step,
    top = Math.max(bottom + step * 4, Math.ceil(max / step) * step)
  const ticks = Array.from(
    { length: Math.round((top - bottom) / step) + 1 },
    (_, i) => top - i * step,
  )
  const x = (i: number) => (i * 600) / 20,
    y = (v: number) => ((top - v) / (top - bottom)) * 136
  const now = hover != null && hover < h.length ? hover : null
  const colors = ['#09a484', '#8470e9']
  const plot = useRef<HTMLDivElement>(null)
  return (
    <section className="box trend">
      <div className="panel-title">
        <h2>{['存储净增长', '会话净增长', '共享净增长'][series]}</h2>
        <span className="hint" title="按会话文件和共享文件的逻辑长度变化计算">
          <Clock3 size={14} />近 5 分钟
        </span>
      </div>
      <div className="measure">
        <div>
          {net ? (
            <Amount value={series === 1 ? net.sessions : series === 2 ? net.shared : net.total} sign />
          ) : (
            <strong className="warm">
              {anyGap ? '采样有缺口' : data.paused ? '已暂停' : '正在建立基线'}
            </strong>
          )}
        </div>
        <div className="keys">
          {['会话', '共享'].map((name, i) => (
            <button
              key={i}
              aria-pressed={series === 0 || series === i + 1}
              title="单独查看或恢复全部曲线"
              onClick={() => setSeries(series === i + 1 ? 0 : i + 1)}
            >
              <i style={{ background: colors[i] }} />
              {name}
            </button>
          ))}
        </div>
      </div>
      {!net && (
        <div className="building">
          {anyGap ? '等待下次有效采样' : '已采样 ' + h.length + ' / 21 次，窗口完成后显示净增量'}
        </div>
      )}
      <div
        className="plot"
        ref={plot}
        onMouseLeave={() => setHover(null)}
        onMouseMove={(e) => {
          const box = plot.current!.getBoundingClientRect()
          setHover(
            Math.max(
              0,
              Math.min(h.length - 1, Math.round(((e.clientX - box.left) / box.width) * 20)),
            ),
          )
        }}
      >
        {ticks.map((t) => (
          <span key={t} className="axis" style={{ top: (y(t) / 136) * 100 + '%' }}>
            {t === 0 ? '0' : +(t / unit).toFixed(1) + ' ' + suffix}
          </span>
        ))}
        <svg viewBox="0 0 600 136" preserveAspectRatio="none">
          <defs>
            {colors.map((c, i) => (
              <linearGradient key={i} id={id + i} x1="0" y1="0" x2="0" y2="1">
                <stop offset="0" stopColor={c} stopOpacity={i ? 0.18 : 0.27} />
                <stop offset="1" stopColor={c} stopOpacity=".01" />
              </linearGradient>
            ))}
          </defs>
          {ticks.map((t) => (
            <path
              key={t}
              d={'M0 ' + y(t) + ' H600'}
              stroke="#e1e8e9"
              strokeDasharray={t === 0 ? '' : '4 4'}
              vectorEffect="non-scaling-stroke"
            />
          ))}
          {[s1, s2].map((list, k) => {
            if (series !== 0 && series !== k + 1) return null
            const points = list.map((v, i) => [x(i), y(v)] as XY)
            const line = curve(points)
            return (
              <g key={k}>
                <path
                  d={line + ' L' + x(list.length - 1) + ' ' + y(0) + ' L0 ' + y(0) + 'Z'}
                  fill={'url(#' + id + k + ')'}
                />
                <path
                  d={line}
                  stroke={colors[k]}
                  fill="none"
                  strokeWidth={k ? 2 : 2.6}
                  strokeLinecap="round"
                  vectorEffect="non-scaling-stroke"
                />
              </g>
            )
          })}
          {now != null && (
            <path d={'M' + x(now) + ' 0v136'} stroke="#91a1ab" strokeDasharray="3 3" />
          )}
        </svg>
        {[s1, s2].map((list, k) => {
          const index = now ?? list.length - 1
          return series !== 0 && series !== k + 1 ? null : (
            <span
              key={k}
              className="point"
              style={{
                background: colors[k],
                left: index * 5 + '%',
                top: (y(list[index]) / 136) * 100 + '%',
              }}
            />
          )
        })}
        {[0, 4, 8, 12, 16, 20].map((i) => (
          <span key={i} className="tick" style={{ left: i * 5 + '%' }}>
            {stamp(first.time + i * 15000)}
          </span>
        ))}
        {now != null && (
          <div
            className="tip"
            style={{ left: 'clamp(0px, ' + now * 5 + '% - 70px, 100% - 154px)' }}
          >
            <b>{stamp(h[now].time, true)}</b>
            <p>
              会话 <span>{fmt(s1[now], true)}</span>
            </p>
            <p>
              共享 <span>{fmt(s2[now], true)}</span>
            </p>
          </div>
        )}
      </div>
    </section>
  )
}
export function Amount({ value, sign = false }: { value: number; sign?: boolean }) {
  const [number, unit] = fmt(value, sign).split(' ')
  return (
    <>
      <strong>{number}</strong> <span>{unit}</span>
    </>
  )
}
export function Breakdown({ data, details }: { data: Data; details: () => void }) {
  const { all, categories } = metrics(data)
  const [over, setOver] = useState(-1)
  const tt = data.report.totals
  const selected = categories[over]
  let start = 0
  const size = selected?.bytes ?? all
  const [n, u] = fmt(size).split(' ')
  return (
    <section className="box breakdown">
      <div className="panel-title">
        <h2>存储分布</h2>
        <button className="icon info" onClick={details} title="查看扫描范围和归组依据">
          <Info size={17} />
        </button>
      </div>
      <div className="ring-wrap">
        <div className="ring">
          <svg viewBox="0 0 128 128">
            <circle cx="64" cy="64" r="56" fill="none" stroke="#edf1f3" strokeWidth="12" />
            {categories.map((c, i) => {
              const offset = start
              const percent = (c.bytes / all) * 100
              start += percent
              const gap = categories.length > 1 ? Math.min(0.84, percent * 0.12) : 0
              return (
                <circle
                  key={i}
                  cx="64"
                  cy="64"
                  r="56"
                  pathLength="100"
                  fill="none"
                  stroke={c.color}
                  strokeWidth={over === i ? 15 : 12}
                  opacity={over < 0 || over === i ? 1 : 0.35}
                  strokeDasharray={Math.max(0, percent - gap) + ' ' + (100 - percent + gap)}
                  strokeDashoffset={-offset}
                  transform="rotate(-90 64 64)"
                  onMouseEnter={() => setOver(i)}
                  onMouseLeave={() => setOver(-1)}
                />
              )
            })}
          </svg>
          <div>
            <b>{selected ? ((selected.bytes / all) * 100).toFixed(1) + '%' : n}</b>
            <span>{selected ? selected.name : '总计 ' + u}</span>
          </div>
        </div>
        <div className="legend">
          {categories.map((c, i) => (
            <div key={i} onMouseEnter={() => setOver(i)} onMouseLeave={() => setOver(-1)}>
              <i style={{ background: c.color }} />
              <span>{c.name}</span>
              <b>{fmt(c.bytes)}</b>
            </div>
          ))}
        </div>
      </div>
      <button className="coverage" onClick={details}>
        <Files size={15} />
        {tt.session_files} 个会话文件
        <span className="line" />
        <GitFork size={15} />
        {data.metadata ? tt.spawns + ' 个子任务' : '未开启分组'}
        <ChevronRight size={15} />
      </button>
    </section>
  )
}
