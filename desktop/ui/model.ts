declare const __APP_VERSION__: string
export const VERSION = __APP_VERSION__
export const MiB = 1024 ** 2,
  GiB = 1024 ** 3
export type Page = 'home' | 'sessions' | 'shared' | 'events' | 'settings'
export type Mode = 'demo' | 'archive' | 'shared' | 'local'
export type Trend = { net_1m: number; net_5m: number }
export type Member = {
  id: string
  depth: number
  parent?: string
  forked_from?: string
  kind: string
  earliest_header?: string
  issue?: string
  files: number
  bytes: number
  trend?: Trend
}
export type Row = {
  id: string
  title?: string
  link?: string
  last_file_change?: string
  bytes: number
  files: number
  archived_files: number
  spawns: number
  guardians: number
  trend?: Trend
  members?: Member[]
}
export type Incident = {
  time: number
  kind: string
  id?: string
  five?: number
  last?: number
  low?: boolean
  free: number | null
  growth_mib: number
  low_gib: number
}
export type Data = {
  growth_mib: number
  low_gib: number
  mode: Mode
  home: string
  metadata: boolean
  titles: boolean
  paused: boolean
  muted: boolean
  history: { time: number; sessions: number; shared: number; unassigned: number; sizes: Record<string, number> }[]
  events: Incident[]
  report: {
    groups: Row[]
    shared: Row[]
    unresolved?: Member[]
    volume_available_bytes: number | null
    complete_minutes: number
    status: string
    warnings: Record<string, number>
    coverage_gaps: number
    low_space: boolean
    totals: {
      session_files: number
      compressed_files: number
      archived_files: number
      session_bytes: number
      assigned_files: number
      assigned_bytes: number
      unassigned_bytes: number
      thread_ids: number
      roots: number
      named_roots: number
      spawns: number
      guardians: number
      unresolved_threads: number
      shared_files: number
      shared_bytes: number
    }
  }
}
export const scenarios = {
  demo: '多任务并行',
  archive: '会话归档',
  shared: '共享存储增长',
  local: '本机监测',
}
export const kinds: Record<string, string> = {
  main: '主线程',
  spawn: '委派子任务',
  guardian: '守护线程',
}
export const reasons: Record<string, string> = {
  missing_parent: '缺少父线程记录',
  missing_parent_id: '缺少父线程 ID',
  incomplete_header: '首行尚未写完',
  unexpected_header: '未知首行格式',
  zstd_error: '压缩解码失败',
  header_limit: '首行超过限制',
  unknown_source: '未知来源',
  missing_root_id: '缺少根 ID',
  root_conflict: '根会话冲突',
  parent_conflict: '父 ID 冲突',
  cycle: '父子关系循环',
  unresolved_ancestor: '上游关系未确认',
  conflicting_headers: '同线程声明不一致',
  unverified_link: '无法确认全部硬链接均在授权范围内',
  reparse_skipped: '跳过目录链接',
  index_unavailable: '标题索引不可用',
  unreadable_header: '会话头无法读取',
  directory_unavailable: '目录不可访问',
  changed_during_scan: '读取时文件发生变化',
  file_skipped: '已跳过不可访问的文件',
}
export const fmt = (n: number | null | undefined, sign = false, precision = 2) => {
  if (n == null) return '—'
  const x = Math.abs(n)
  const [d, u] =
    x >= GiB ? [GiB, 'GiB'] : x >= MiB ? [MiB, 'MiB'] : x >= 1024 ? [1024, 'KiB'] : [1, 'B']
  return (n < 0 ? '−' : n && sign ? '+' : '') + (x / d).toFixed(d === 1 ? 0 : precision) + ' ' + u
}
export const stamp = (n: number, seconds = false) =>
  new Date(n).toTimeString().slice(0, seconds ? 8 : 5)
export const isDB = (g: Row) => g.id.startsWith('db:')
export const label = (g: Row) => (isDB(g) ? g.id.slice(3) : g.title || '会话 ' + g.id.slice(-8))
export const findRow = (d: Data, id?: string) =>
  [...d.report.groups, ...d.report.shared].find((g) => g.id === id)
export const metrics = (data: Data) => {
  const { session_bytes, assigned_bytes, shared_bytes, unassigned_bytes } = data.report.totals
  const children = data.report.groups.reduce(
    (sum, g) => sum + (g.members || []).reduce((s, n) => s + (n.kind === 'main' ? 0 : n.bytes), 0),
    0,
  )
  return {
    all: session_bytes + shared_bytes,
    categories: [
      { name: '主线程', bytes: assigned_bytes - children, color: '#0ba88a' },
      { name: '子任务与守护', bytes: children, color: '#ffb458' },
      { name: '共享存储', bytes: shared_bytes, color: '#8373e8' },
      { name: data.metadata ? '未归组' : '仅查属性', bytes: unassigned_bytes, color: '#9bafc2' },
    ].filter((x) => x.bytes > 0),
  }
}
export const windowReady = (data: Data) =>
  data.history.length === 21 && data.report.complete_minutes === 5 && data.report.status === 'ready'

// Compare integer byte deltas before rounding for display. The session
// total includes files without a verified root. Members are already in rows.
export function windowStats(data: Data) {
  if (!windowReady(data)) return null
  const { history, report } = data
  const first = history[0], last = history.at(-1)!
  const sessions = last.sessions - first.sessions
  const shared = last.shared - first.shared
  const unassigned = last.unassigned - first.unassigned
  const agrees = (rows: Row[], expected: number) =>
    rows.every(g => g.trend != null && g.trend.net_5m === g.bytes - (first.sizes[g.id] ?? 0)) &&
    rows.reduce((sum, g) => sum + g.trend!.net_5m, 0) === expected
  const reconciled = agrees(report.groups, sessions - unassigned) && agrees(report.shared, shared)
  return { sessions, shared, unassigned, total: sessions + shared, reconciled }
}

export function safeReport(data: Data, format: 'md' | 'json') {
  const { report: r, history: h } = data
  const s = r.totals
  const net = windowStats(data)
  const mib = (x: number) => Math.round((x / MiB) * 100) / 100
  const result = {
    version: VERSION,
    source: data.mode === 'local' ? 'local' : 'example',
    observed_seconds: h.length ? Math.round((h.at(-1)!.time - h[0].time) / 1000) : 0,
    window: r.status,
    samples: h.length,
    net_5m: net && {
      total_mib: mib(net.total),
      session_mib: mib(net.sessions),
      shared_mib: mib(net.shared),
      unassigned_mib: mib(net.unassigned),
      reconciled: net.reconciled,
    },
    files: s.session_files,
    assigned_files: s.assigned_files,
    roots: s.roots,
    delegated: s.spawns,
    guardians: s.guardians,
    coverage_gaps: r.coverage_gaps,
    session_mib: mib(s.session_bytes),
    shared_mib: mib(s.shared_bytes),
    unassigned_mib: mib(s.unassigned_bytes),
    events: data.events.map((e) => ({
      type: e.kind,
      low_space: !!e.low,
      net_mib: e.five == null ? null : mib(e.five),
    })),
    rows: [...r.groups, ...r.shared].map((g, i) => ({
      alias: (isDB(g) ? 'DB' : 'S') + String(i + 1),
      files: g.files,
      spawns: g.spawns,
      size_mib: mib(g.bytes),
      net_5m_mib: net && g.trend ? mib(g.trend.net_5m) : null,
    })),
  }
  if (format === 'json') return JSON.stringify(result, null, 2)
  return [
    '# SessionDelta · 存储诊断',
    '',
    (result.source === 'example' ? '模拟数据' : '本机采样') +
      ' · 已观察 ' +
      result.observed_seconds +
      ' 秒 · 采样缺口 ' +
      result.coverage_gaps,
    '',
    '会话文件 ' +
      s.session_files +
      ' 份，已归组 ' +
      s.assigned_files +
      ' 份。共 ' +
      s.roots +
      ' 个会话，' +
      s.spawns +
      ' 个委派子任务。',
    '',
    net
      ? '5 分钟净增 ' + fmt(net.total, true) + ' · 会话 ' + fmt(net.sessions, true) +
        '（含未归组 ' + fmt(net.unassigned, true) + '） · 共享 ' + fmt(net.shared, true) +
        (net.reconciled ? ' · 明细核对一致' : ' · 明细存在差异')
      : '暂无完整的五分钟可比窗口',
    '',
    '会话 ' +
      result.session_mib +
      ' MiB · 共享 ' +
      result.shared_mib +
      ' MiB · 未归组 ' +
      result.unassigned_mib +
      ' MiB',
    '',
    '| 代号 | 文件 | 委派 | 占用 MiB | 五分钟净增 MiB |',
    '| --- | ---: | ---: | ---: | ---: |',
    ...result.rows.map(
      (g) =>
        '| ' + [g.alias, g.files, g.spawns, g.size_mib, g.net_5m_mib ?? '—'].join(' | ') + ' |',
    ),
    '',
    '事件记录 ' + result.events.length + ' 条',
    ...result.events.map(
      (e) =>
        '- ' +
        e.type +
        (e.low_space ? ' · 卷空间偏低' : '') +
        (e.net_mib == null ? '' : ' · ' + e.net_mib + ' MiB'),
    ),
    '',
    '按可访问文件逻辑长度计量。缺少可比窗口时不计算净增。',
  ].join('\n')
}

interface Host {
  Get(): Promise<Data>
  Home(): Promise<string>
  Choose(): Promise<string>
  Connect(path: string, metadata: boolean, titles: boolean): Promise<void>
  Example(name: string): Promise<void>
  Pause(): Promise<void>
  Mute(): Promise<void>
  Rules(growth: number, low: number): Promise<void>
  Background(): Promise<void>
}
interface Runtime {
  EventsOn(event: string, fn: () => void): () => void
  WindowMinimise(): void
  WindowToggleMaximise(): void
  WindowIsMaximised(): Promise<boolean>
  ClipboardSetText(s: string): Promise<boolean>
  Quit(): void
}
declare global {
  interface Window {
    go: { main: { App: Host } }
    runtime: Runtime
  }
}
export const api = () => window.go.main.App
