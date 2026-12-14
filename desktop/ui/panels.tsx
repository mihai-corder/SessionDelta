import React, { useEffect, useState } from 'react'
import {
  ArrowUpRight,
  ArrowUp,
  ArrowDown,
  ChevronRight,
  Copy,
  Search,
  GitFork,
  Box,
  Database,
  Files,
  ShieldCheck,
  FolderOpen,
  LockKeyhole,
  Layers3,
  Bell,
  Archive,
  FileText,
  Clipboard,
  GitBranch,
  TriangleAlert,
  ChevronDown,
  Server,
} from 'lucide-react'
import {
  api,
  Data,
  Member,
  Row,
  findRow,
  fmt,
  isDB,
  kinds,
  label,
  reasons,
  safeReport,
  windowReady,
  stamp,
} from './model'
import { Spark } from './charts'

export type Panel = 'report' | 'connect' | 'coverage' | 'tray' | 'example' | null
type ShowRow = (g: Row, focus?: string) => void
export function Empty({ children }: { children: React.ReactNode }) {
  return (
    <div className="empty">
      <Search size={24} />
      {children}
    </div>
  )
}
export function Toggle({
  value,
  onChange,
  disabled = false,
  name,
}: {
  value: boolean
  onChange: () => void
  disabled?: boolean
  name: string
}) {
  return (
    <button
      className="switch"
      role="switch"
      aria-label={name}
      aria-checked={value}
      disabled={disabled}
      onClick={onChange}
    >
      <i />
    </button>
  )
}
const tiles = [Layers3, FileText, Box, Database, GitBranch, Server, FolderOpen, Files]
export function Ranking({
  data,
  mode,
  open,
  connect,
  all,
}: {
  data: Data
  mode: 'home' | 'sessions' | 'shared'
  open: ShowRow
  connect: () => void
  all: () => void
}) {
  const [q, setQ] = useState('')
  const [page, setPage] = useState(0)
  const preview = mode === 'home' && !q
  const pageSize = preview ? 6 : 50
  useEffect(() => setPage(0), [mode, q])
  const [sort, setSort] = useState<'growth' | 'size' | null>(null)
  const [asc, direction] = useState(false)
  const shared = mode === 'shared'
  const r = data.report
  const ready = windowReady(data)
  const by = ready ? (sort ?? 'growth') : 'size'
  const needle = q
    .trim()
    .toLowerCase()
    .replace(/^codex:\/\/threads\//, '')
  const matches = (id: string) => id.toLowerCase().includes(needle)
  const rows = (shared ? r.shared : r.groups).filter(
    (g) => !needle || matches(label(g)) || matches(g.id) || g.members?.some((m) => matches(m.id)),
  )
  const pages = Math.ceil(rows.length / pageSize)
  const current = Math.max(0, Math.min(page, pages - 1))
  const score = (g: Row) => (by === 'size' ? g.bytes : g.trend?.net_5m)
  rows.sort((a, b) => {
    const l = score(a),
      r = score(b)
    if (l == null || r == null) return l == null ? (r == null ? b.bytes - a.bytes : 1) : -1
    return (asc ? l - r : r - l) || b.bytes - a.bytes
  })
  function order(s: 'growth' | 'size', flip = false) {
    direction(flip && s === by ? !asc : false)
    setPage(0)
    setSort(s)
  }
  const Arrow = asc ? ArrowUp : ArrowDown
  return (
    <section className="box ranks">
      <div className="rank-title">
        <h2>
          {shared ? '数据库家族' : mode === 'home' ? '会话排行' : '全部会话'}
          <small>{rows.length}</small>
        </h2>
        <div className="search">
          <Search size={15} />
          <input
            type="search"
            placeholder={shared ? '搜索共享文件' : '搜索会话或任务 ID'}
            value={q}
            onChange={(e) => setQ(e.target.value)}
            aria-label="搜索"
          />
        </div>
        <div className="segment">
          <button
            className={by === 'growth' ? 'chosen' : ''}
            disabled={!ready}
            title={ready ? '按五分钟净增长排序' : '完整采样 5 分钟后启用'}
            onClick={() => order('growth')}
          >
            按增长
          </button>
          <button className={by === 'size' ? 'chosen' : ''} onClick={() => order('size')}>
            按占用
          </button>
        </div>
      </div>
      <div className="grid-row headings">
        <span>{shared ? '共享文件' : '会话名称'}</span>
        <span>{shared ? '文件数' : '子任务'}</span>
        <button onClick={() => order('size', true)}>
          当前占用{by === 'size' && <Arrow size={13} />}
        </button>
        <span>变化趋势</span>
        <button disabled={!ready} onClick={() => order('growth', true)}>
          5 分钟净增{by === 'growth' && <Arrow size={13} />}
        </button>
        <span />
      </div>
      {!shared && !data.metadata ? (
        <Empty>
          当前只读文件属性，开启会话分组即可查看排行。
          <button className="primary" onClick={connect}>
            设置读取范围
          </button>
        </Empty>
      ) : rows.length === 0 ? (
        <Empty>
          {needle ? '未找到匹配项，试试完整 ID 或其他关键词' : '当前范围内暂无可展示的记录'}
        </Empty>
      ) : (
        rows.slice(current * pageSize, (current + 1) * pageSize).map((g, i) => {
          const matched = needle
            ? g.members?.find((n) => n.kind !== 'main' && matches(n.id))
            : undefined
          const index = shared ? 3 : parseInt(g.id.slice(2, 8), 16) || i
          const Tile = shared ? Database : tiles[(index - 1) % tiles.length] || Layers3
          const net = g.trend?.net_5m
          const values = data.history.map((x) => x.sizes[g.id]).filter((v) => v != null)
          return (
            <button key={g.id} className="grid-row item" onClick={() => open(g, matched?.id)}>
              <span className="row-name">
                <span className={'tile t' + ((index - 1) % 5)}>
                  <Tile size={18} />
                </span>
                <span>
                  <b title={label(g)}>{label(g)}</b>
                  <small>
                    {shared
                      ? 'SQLite 及附属文件'
                      : matched
                        ? '匹配子任务 · ' + matched.id.slice(-8)
                        : g.id.slice(-8) + (g.archived_files ? '  ·  含归档' : '')}
                  </small>
                </span>
              </span>
              <span className="count">
                {shared ? (
                  g.files
                ) : g.spawns ? (
                  <>
                    <GitFork size={14} />
                    {g.spawns}
                  </>
                ) : (
                  '—'
                )}
              </span>
              <span className="size">{fmt(g.bytes)}</span>
              <Spark values={values} />
              <b className={net ? 'positive' : 'neutral'}>{fmt(net, true)}</b>
              <ChevronRight size={16} />
            </button>
          )
        })
      )}
      {!preview && pages > 1 && (
        <div className="rank-title pagination">
          <button className="secondary" disabled={current === 0} onClick={() => setPage(current - 1)}>上一页</button>
          <span>第 {current + 1} / {pages} 页</span>
          <button className="secondary" disabled={current + 1 === pages} onClick={() => setPage(current + 1)}>下一页</button>
        </div>
      )}
      {preview && rows.length > 6 && (
        <button className="all-link" onClick={all}>
          查看全部 {rows.length} 个会话
          <ArrowUpRight size={14} />
        </button>
      )}
    </section>
  )
}

export function Details({
  g,
  focus,
  copy,
  local,
}: {
  g: Row
  focus?: string
  copy: (s: string) => void
  local: boolean
}) {
  const [guards, setGuards] = useState(true)
  useEffect(() => {
    if (focus) document.getElementById('target')?.scrollIntoView({ block: 'center' })
  }, [focus])
  const db = isDB(g)
  return (
    <div className="drawer-content">
      <h3 className="record-name">{label(g)}</h3>
      {!db && (
        <button className="mono copy" onClick={() => copy(g.id)} title="复制完整会话 ID">
          {g.id}
          <Copy size={14} />
        </button>
      )}
      <div className="detail-total">
        <div>
          <small>当前占用</small>
          <b>{fmt(g.bytes)}</b>
        </div>
        <div>
          <small>5 分钟净增</small>
          <b className="positive">{fmt(g.trend?.net_5m, true)}</b>
        </div>
        <div>
          <small>最近 1 分钟</small>
          <b>{fmt(g.trend?.net_1m, true)}</b>
        </div>
      </div>
      {db ? (
        <div className="notice">
          <Database size={19} />
          <div>
            <b>共享存储 · {g.files} 个文件</b>
            <p>
              合并计算同目录下的数据库与
              WAL、SHM、回滚日志。无法从这些文件的大小判断由哪次会话引起。
            </p>
          </div>
        </div>
      ) : (
        <>
          <div className="panel-title">
            <h2>任务结构</h2>
            <span className="hint">
              {g.spawns} 个委派 · {g.guardians} 个守护
            </span>
          </div>
          {g.guardians > 0 && (
            <label className="check">
              <input type="checkbox" checked={guards} onChange={() => setGuards(!guards)} />
              显示守护线程
            </label>
          )}
          <div className="members">
            {g.members
              ?.filter((n) => guards || n.kind !== 'guardian')
              .map((n) => <Node key={n.id} n={n} active={focus === n.id} copy={copy} />)}
          </div>
          <p className="description">
            组内占用已包含所有子节点。每行只统计该线程自己的文件，守护线程不计入委派数量。
          </p>
          {local && g.link && (
            <button className="secondary fill" onClick={() => copy(g.link!)}>
              <Copy size={15} />
              复制 Codex 会话链接
            </button>
          )}
        </>
      )}
      <h4 className="section-title">识别依据</h4>
      <div className="facts">
        <p>
          数据类型<b>{db ? '共享文件家族' : '首条会话元数据'}</b>
        </p>
        <p>
          文件数量<b>{g.files}</b>
        </p>
        {!db && (
          <p>
            位于归档目录<b>{g.archived_files}</b>
          </p>
        )}
        {g.last_file_change && (
          <p>
            文件最近修改
            <b>{new Date(g.last_file_change).toLocaleString('zh-CN', { hour12: false })}</b>
          </p>
        )}
      </div>
    </div>
  )
}
function Node({ n, active, copy }: { n: Member; active: boolean; copy: (s: string) => void }) {
  const [expanded, set] = useState(active)
  const Icon = n.kind === 'main' ? Layers3 : n.kind === 'guardian' ? ShieldCheck : GitFork
  return (
    <div
      id={active ? 'target' : undefined}
      className={'member ' + (active ? 'highlight' : '')}
      style={{ marginLeft: Math.min(n.depth, 5) * 15 }}
    >
      <button className="node" onClick={() => set(!expanded)} aria-expanded={expanded}>
        <Icon size={17} />
        <span>
          <b>{kinds[n.kind] || '未确认'}</b>
          <small>
            {n.id.slice(-8)} · {n.files} 个文件
          </small>
        </span>
        <span>
          <b>{fmt(n.bytes)}</b>
          <small className={n.trend?.net_5m ? 'positive' : ''}>{fmt(n.trend?.net_5m, true)}</small>
        </span>
        <ChevronDown className={expanded ? 'up' : ''} size={15} />
      </button>
      {expanded && (
        <div className="node-more">
          {[
            ['线程', n.id],
            ['父级', n.parent],
            ['分支来源', n.forked_from],
          ].map(
            ([name, id]) =>
              id && (
                <button key={name} className="mono copy" onClick={() => copy(id)}>
                  {name} {id}
                  <Copy size={12} />
                </button>
              ),
          )}
          {n.earliest_header && (
            <small>
              最早记录 {new Date(n.earliest_header).toLocaleString('zh-CN', { hour12: false })}
            </small>
          )}
        </div>
      )}
    </div>
  )
}

export function Coverage({ d }: { d: Data }) {
  const r = d.report,
    t = r.totals
  return (
    <div className="drawer-content">
      <div className="notice">
        <ShieldCheck size={20} />
        <div>
          <b>{d.metadata ? '文件头归组' : '仅文件属性'}</b>
          <p>
            {d.metadata
              ? '按线程 ID、根与直接父级交叉核对。分支、守护及委派分别处理。'
              : '没有授权读取元数据，所有会话文件仅计入存量。'}
          </p>
        </div>
      </div>
      <h4 className="section-title">采集范围</h4>
      <div className="facts">
        {[
          ['会话文件', t.session_files],
          ['其中压缩文件', t.compressed_files],
          ['归档目录文件', t.archived_files],
          ['已归组文件', t.assigned_files],
          ['已归组占用', fmt(t.assigned_bytes)],
          ['未归组占用', fmt(t.unassigned_bytes)],
          ['守护线程', t.guardians],
          ['已匹配标题', d.titles ? t.named_roots + ' / ' + t.roots : '未开启'],
          ['共享文件', t.shared_files],
          ['扫描缺口', r.coverage_gaps],
        ].map(([s, v]) => (
          <p key={s}>
            {s}
            <b>{v}</b>
          </p>
        ))}
      </div>
      <h4 className="section-title">诊断信息</h4>
      <div className="facts">
        {Object.keys(r.warnings).length ? (
          Object.entries(r.warnings).map(([s, n]) => (
            <p key={s}>
              {reasons[s] || s}
              <b>{n}</b>
            </p>
          ))
        ) : (
          <p>本次采样未发现异常</p>
        )}
        {r.unresolved?.map((n) => (
          <p key={n.id}>
            {n.id.slice(-8)} · {reasons[n.issue!] || '未确认'}
            <b>{fmt(n.bytes)}</b>
          </p>
        ))}
      </div>
      <p className="description">
        按逻辑文件长度统计。未归组、未完整采样或未在客户端列出的记录均不代表可回收空间。
      </p>
    </div>
  )
}
export function Consent({ d, done }: { d: Data; done: () => void }) {
  const [path, setPath] = useState(d.home),
    [meta, setMeta] = useState(d.mode === 'local' && d.metadata),
    [titles, setTitles] = useState(d.mode === 'local' && d.titles)
  const [busy, setBusy] = useState(false),
    [err, setError] = useState('')
  useEffect(() => {
    if (!path) api().Home().then(setPath)
  }, [])
  async function connect() {
    setBusy(true)
    setError('')
    try {
      await api().Connect(path, meta, titles)
      done()
    } catch (e) {
      setError(
        String(e).includes('no_session')
          ? '没有找到 sessions 或 archived_sessions，请选择 Codex 数据目录。'
          : '无法读取该位置。请选择本机 NTFS 磁盘上的实际目录，并检查访问权限。',
      )
      setBusy(false)
    }
  }
  return (
    <div className="consent">
      <p className="description">
        选择允许读取的内容。只在本机分析，不需要登录或桌面连接器。切换数据源将重建监测窗口。
      </p>
      <h4>Codex 数据目录</h4>
      <div className="path">
        <span title={path}>{path}</span>
        <button
          className="icon"
          title="选择目录"
          onClick={async () => {
            const p = await api().Choose()
            if (p) setPath(p)
          }}
        >
          <FolderOpen size={17} />
        </button>
      </div>
      <div className="opt">
        <Files />
        <div>
          <b>文件属性</b>
          <p>文件身份、时间、大小和卷可用空间</p>
        </div>
        <LockKeyhole size={16} />
      </div>
      <div className="opt">
        <GitFork />
        <div>
          <b>识别会话和子任务</b>
          <p>仅解析普通及压缩记录首行，最多 256 KiB。头部可能含有路径、指令等敏感字段。</p>
        </div>
        <Toggle
          name="识别会话和子任务"
          value={meta}
          onChange={() => {
            setMeta(!meta)
            if (meta) setTitles(false)
          }}
        />
      </div>
      <div className={'opt ' + (!meta ? 'disabled' : '')}>
        <FileText />
        <div>
          <b>显示本机标题</b>
          <p>额外读取标题索引，仅用于显示与搜索。</p>
        </div>
        <Toggle
          name="显示本机标题"
          value={titles}
          disabled={!meta}
          onChange={() => setTitles(!titles)}
        />
      </div>
      {err && <p className="error">{err}</p>}
      <button className="primary fill" disabled={busy || !path} onClick={connect}>
        {busy ? '正在读取…' : meta ? '开始会话监测' : '仅监测文件属性'}
        <ArrowUpRight size={16} />
      </button>
    </div>
  )
}

export function Report({ d, copy }: { d: Data; copy: (s: string) => void }) {
  const [format, setFormat] = useState<'md' | 'json'>('md')
  const text = safeReport(d, format)
  return (
    <div className="report">
      <div className="panel-title">
        <span className="hint">
          <ShieldCheck size={16} />
          已移除标题、路径、时间及真实 ID
        </span>
        <div className="segment">
          <button className={format === 'md' ? 'chosen' : ''} onClick={() => setFormat('md')}>
            Markdown
          </button>
          <button className={format === 'json' ? 'chosen' : ''} onClick={() => setFormat('json')}>
            JSON
          </button>
        </div>
      </div>
      {d.mode === 'local' && (
        <p className="hint">
          {d.paused ? '已暂停' : '每 15 秒更新'} · 上次采样 {stamp(d.history.at(-1)!.time, true)}
        </p>
      )}
      <pre>{text}</pre>
      <button className="primary fill" onClick={() => copy(text)}>
        <Clipboard size={16} />
        复制预览内容
      </button>
    </div>
  )
}

export function Events({ d, open }: { d: Data; open: ShowRow }) {
  return (
    <section className="box log">
      <div className="panel-title">
        <h2>
          本次监测 <small>{d.events.length}</small>
        </h2>
        <button className="secondary" onClick={() => api().Mute()}>
          <Bell size={16} />
          {d.muted ? '恢复通知' : '静音通知'}
        </button>
      </div>
      {d.events.length === 0 ? (
        <Empty>还没有监测事件</Empty>
      ) : (
        d.events.map((e, i) => {
          const g = findRow(d, e.id)
          const heading =
            e.kind === 'gap'
              ? '采样中断'
              : e.kind === 'scope'
                ? '监测范围变化'
                : e.kind === 'move'
                  ? '会话移入归档'
                  : e.kind === 'low'
                    ? '磁盘余量偏低'
                    : (e.kind === 'multiple'
                        ? '多个对象'
                        : e.id?.startsWith('db:')
                          ? '共享存储'
                          : '会话') +
                      '持续增长' +
                      (e.low ? '，磁盘余量偏低' : '')
          return (
            <article key={i}>
              <span className="tile t3">{e.kind === 'move' ? <Archive /> : <TriangleAlert />}</span>
              <div>
                <b>{heading}</b>
                <small>
                  {stamp(e.time, true)}
                  {g ? ' · ' + label(g) : ''}
                </small>
                <p>
                  {e.five != null
                    ? '5 分钟增长 ' + fmt(e.five) + '，末分钟增长 ' + fmt(e.last) + '。'
                    : e.kind === 'move'
                      ? '同一文件身份从普通目录移入归档目录，净增长 0 B。'
                      : e.kind === 'low'
                        ? '卷可用空间连续两次低于 ' + e.low_gib + ' GiB。'
                        : '重新积累可比较的五分钟窗口。'}
                  {e.free != null ? '卷可用 ' + fmt(e.free) + '。' : ''}
                </p>
                {e.five != null && (
                  <p>
                    五分钟净增达到 {e.growth_mib} MiB，且末两分钟各增长至少 {e.growth_mib / 8} MiB。
                    {g && isDB(g) ? '共享存储无法归属到单个会话。' : ''}
                  </p>
                )}
                {g && (
                  <button className="text-button" onClick={() => open(g)}>
                    查看当前详情
                    <ChevronRight size={15} />
                  </button>
                )}
              </div>
            </article>
          )
        })
      )}
    </section>
  )
}
