import { useState, useEffect, useRef } from 'react'
import { createRoot } from 'react-dom/client'
import {
  Archive,
  Bell,
  BellOff,
  Check,
  ChevronDown,
  ChevronRight,
  Database,
  FileText,
  FlaskConical,
  HardDrive,
  Layers3,
  LayoutDashboard,
  Minus,
  Monitor,
  Pause,
  Play,
  PlugZap,
  Settings2,
  ShieldCheck,
  Square,
  X,
  TriangleAlert,
  ScanLine,
  FolderTree,
  Inbox,
  Clock3,
  Copy,
} from 'lucide-react'
import { VERSION, api, Data, Mode, Page, Row, scenarios, stamp, fmt, findRow, isDB } from './model'
import { Chart, Breakdown } from './charts'
import { Ranking, Consent, Details, Report, Events, Coverage, Panel, Toggle } from './panels'
import './style.css'

const navigation = [
  { id: 'home', name: '监测概览', icon: LayoutDashboard },
  { id: 'sessions', name: '会话列表', icon: Layers3 },
  { id: 'shared', name: '共享存储', icon: Database },
  { id: 'events', name: '事件记录', icon: Bell },
] as const
const panels = {
  report: '脱敏报告预览',
  coverage: '扫描与归组详情',
  connect: '连接本机',
  tray: '收到托盘',
  example: '切换到示例数据',
}
function Logo() {
  return (
    <div className="brand">
      <svg width="35" height="35" viewBox="0 0 40 40" fill="none">
        <path d="M2 33 18 5q2-3 4 0l6 11h-8l-8 14q-2 4-5 4H3q-2 0-1-1" fill="#56ebc0" />
        <path d="M15 34l4-7h9l-5-9h8l7 13q2 3-2 3Z" fill="#42c5ce" />
      </svg>
      Session<span>Delta</span>
    </div>
  )
}
function WindowBar({ tray }: { tray: () => void }) {
  const [max, setMax] = useState(false)
  useEffect(() => {
    const sync = () => window.runtime.WindowIsMaximised().then(setMax)
    window.addEventListener('resize', sync)
    sync()
    return () => window.removeEventListener('resize', sync)
  }, [])
  return (
    <div className="bar drag">
      <button onClick={tray} title="收到系统托盘" className="to-tray">
        <Inbox size={15} />
      </button>
      <i />
      <button title="最小化" onClick={() => window.runtime.WindowMinimise()}>
        <Minus size={15} />
      </button>
      <button title={max ? '还原' : '最大化'} onClick={() => window.runtime.WindowToggleMaximise()}>
        {max ? <Copy size={13} /> : <Square size={13} />}
      </button>
      <button className="close" title="完全退出" onClick={() => window.runtime.Quit()}>
        <X size={17} />
      </button>
    </div>
  )
}
function App() {
  const [d, setData] = useState<Data | null>(null)
  const [page, setPage] = useState<Page>('home')
  const [panel, setPanel] = useState<Panel>(null)
  const [detail, view] = useState<{ id: string; focus?: string } | null>(null)
  const [menu, menuSet] = useState(false)
  const [toast, notify] = useState('')
  const [loadErr, setLoadErr] = useState(false)
  const counter = useRef(0)
  const flash = useRef<number | undefined>(undefined)
  const main = useRef<HTMLDivElement>(null)
  async function update() {
    const n = ++counter.current
    try {
      const state = await api().Get()
      if (n === counter.current) {
        setData(state)
        setLoadErr(false)
      }
    } catch {
      setLoadErr(true)
    }
  }
  function close() {
    setPanel(null)
    view(null)
    menuSet(false)
  }
  function go(to: Page) {
    close()
    setPage(to)
    main.current?.scrollTo(0, 0)
  }
  function open(g: Row, focus?: string) {
    setPanel(null)
    view({ id: g.id, focus })
  }
  function say(s: string) {
    notify(s)
    window.clearTimeout(flash.current)
    flash.current = window.setTimeout(() => notify(''), 2400)
  }
  async function copy(s: string) {
    try {
      const ok = await window.runtime.ClipboardSetText(s)
      say(ok === false ? '复制失败，请重试' : '已复制到剪贴板')
    } catch {
      say('复制失败，请重试')
    }
  }
  useEffect(() => {
    update()
    const unsub = window.runtime.EventsOn('sample', update)
    const events = window.runtime.EventsOn('open-events', () => go('events'))
    const outside = (e: MouseEvent) => {
      if (!(e.target as Element).closest('.scenarios')) menuSet(false)
    }
    document.addEventListener('mousedown', outside)
    return () => {
      unsub()
      events()
      document.removeEventListener('mousedown', outside)
    }
  }, [])
  useEffect(() => {
    function key(e: KeyboardEvent) {
      if (e.key === 'Escape') {
        close()
      }
      if (!panel && !detail && e.ctrlKey && (e.key === 'f' || e.key === 'k')) {
        e.preventDefault()
        const target = document.querySelector<HTMLInputElement>('.search input')
        if (target) {
          target.focus()
          target.select()
        } else {
          go('sessions')
          requestAnimationFrame(() =>
            document.querySelector<HTMLInputElement>('.search input')?.focus(),
          )
        }
      }
      if ((panel || detail) && e.key === 'Tab') {
        const els = Array.from(
          document.querySelectorAll<HTMLElement>(
            '.modal button:not(:disabled),.modal input:not(:disabled)',
          ),
        )
        if (!els.length) return
        const i = els.indexOf(document.activeElement as HTMLElement)
        if (i === -1 || (i === els.length - 1 && !e.shiftKey) || (i === 0 && e.shiftKey)) {
          e.preventDefault()
          els[e.shiftKey ? els.length - 1 : 0].focus()
        }
      }
    }
    document.addEventListener('keydown', key)
    return () => document.removeEventListener('keydown', key)
  }, [panel, detail, page])
  useEffect(() => {
    if (panel || detail)
      document.querySelector<HTMLButtonElement>('.modal .x')?.focus({ preventScroll: true })
  }, [panel, detail])
  if (!d)
    return (
      <div className="loading">
        <Logo />
        {loadErr ? (
          <button className="primary" onClick={update}>
            连接失败，点击重试
          </button>
        ) : (
          <span>加载监测视图…</span>
        )}
      </div>
    )
  const demo = d.mode !== 'local'
  const r = d.report,
    t = r.totals
  const free = r.volume_available_bytes
  const active = findRow(d, detail?.id)
  const heading = navigation.find((n) => n.id === page)?.name || '设置'
  const switchExample = async (mode: Mode) => {
    close()
    await api().Example(mode)
    await update()
    go('home')
  }
  const connected = async () => {
    await update()
    go('home')
    say('已连接本机，开始采样')
  }
  const hide = async () => {
    try {
      await api().Background()
      close()
    } catch {
      say('托盘暂不可用，窗口已保留')
    }
  }
  const state = demo ? '示例模式' : d.paused ? '已暂停' : r.coverage_gaps ? '覆盖不完整' : '监测中'
  const connect = () => setPanel('connect')
  return (
    <div className="app">
      <aside>
        <div className="drag">
          <Logo />
        </div>
        <nav>
          {navigation.map(({ icon: Icon, name, id }) => (
            <button key={id} className={page === id ? 'active' : ''} onClick={() => go(id)}>
              <Icon size={19} />
              {name}
              {id === 'events' && d.events.length > 0 && (
                <b className="unread">{d.events.length}</b>
              )}
            </button>
          ))}
          <div className="divider" />
          <button onClick={() => setPanel('report')}>
            <FileText size={19} />
            诊断报告
          </button>
          <button className={page === 'settings' ? 'active' : ''} onClick={() => go('settings')}>
            <Settings2 size={19} />
            设置
          </button>
        </nav>
        <div className="side-bottom">
          <div className={'drive ' + (r.low_space ? 'danger' : '')}>
            <div className="drive-top">
              <HardDrive size={17} />
              {demo ? '模拟磁盘' : d.home.slice(0, 2) + ' 本地磁盘'}
            </div>
            <strong>{fmt(free)}</strong>
            <span>可用</span>
            <div className="drive-rule" />
            <div className="drive-state">
              <i />
              {free == null ? '空间未知' : r.low_space ? '可用空间偏低' : '空间充足'}
            </div>
          </div>
          <div className="foot">
            <ShieldCheck size={14} />
            本地只读<span>v{VERSION}</span>
          </div>
        </div>
      </aside>
      <main>
        <WindowBar tray={() => setPanel('tray')} />
        <div ref={main} className="scroll">
          <header>
            <div className="title">
              <h1>{heading}</h1>
              <span
                className={'tag ' + (demo ? 'demo' : d.paused || r.coverage_gaps ? 'warning' : '')}
              >
                <i />
                {state}
              </span>
            </div>
            <div className="actions">
              {demo ? (
                <>
                  <div className="scenarios">
                    <button
                      className="secondary"
                      aria-expanded={menu}
                      onClick={() => menuSet(!menu)}
                    >
                      <FlaskConical size={16} />
                      {scenarios[d.mode]}
                      <ChevronDown size={14} />
                    </button>
                    {menu && (
                      <div className="popover">
                        <small>选择示例场景</small>
                        {(['demo', 'archive', 'shared'] as const).map((key, i) => (
                          <button key={key} onClick={() => switchExample(key)}>
                            <b>{'ABC'[i]}</b>
                            {scenarios[key]}
                            {d.mode === key && <Check size={15} />}
                          </button>
                        ))}
                      </div>
                    )}
                  </div>
                  <button className="primary" onClick={connect}>
                    <PlugZap size={17} />
                    连接本机
                  </button>
                </>
              ) : (
                <>
                  <span className="updated">上次采样 {stamp(d.history.at(-1)!.time, true)}</span>
                  <button className="secondary" onClick={() => api().Pause()}>
                    {d.paused ? <Play size={15} /> : <Pause size={15} />}
                    {d.paused ? '继续监测' : '暂停'}
                  </button>
                  <button
                    className="secondary square"
                    title={d.muted ? '恢复通知' : '静音通知'}
                    onClick={() => api().Mute()}
                  >
                    {d.muted ? <BellOff size={16} /> : <Bell size={16} />}
                  </button>
                </>
              )}
            </div>
          </header>
          {r.coverage_gaps > 0 && (
            <button className="banner warning" onClick={() => setPanel('coverage')}>
              <TriangleAlert size={17} />
              部分文件无法检查，已暂停增长判断。查看缺口
              <ChevronRight size={16} />
            </button>
          )}
          {page === 'home' && (
            <>
              <div className="hero">
                <Chart key={d.mode} data={d} />
                <Breakdown data={d} details={() => setPanel('coverage')} />
              </div>
              {d.mode === 'archive' && (
                <button className="banner" onClick={() => go('events')}>
                  <Archive size={17} />8 GiB 会话已移至归档，文件身份未变，净增 0 B。
                  <ChevronRight size={16} />
                </button>
              )}
              {r.low_space && (
                <button className="banner warning" onClick={() => go('events')}>
                  <TriangleAlert size={17} />
                  卷可用空间偏低。查看事件与触发依据
                  <ChevronRight size={16} />
                </button>
              )}
            </>
          )}
          {page === 'shared' && (
            <div className="notice">
              <Database size={21} />
              <div>
                <b>共享存储共 {fmt(t.shared_bytes)}</b>
                <p>
                  包含 {t.shared_files}{' '}
                  个数据库及附属文件。按同一目录的文件家族统计，不分摊到具体会话。
                </p>
              </div>
            </div>
          )}
          {page === 'sessions' && d.metadata && (
            <button className="notice scan-data" onClick={() => setPanel('coverage')}>
              <FolderTree size={20} />
              <div>
                <b>
                  {t.roots} 个本地会话 · {t.spawns} 个委派子任务
                </b>
                <p>
                  已归组 {t.assigned_files} / {t.session_files} 个文件，{t.guardians}{' '}
                  个守护线程单独计数。未归组 {fmt(t.unassigned_bytes)}。
                </p>
              </div>
              <ChevronRight size={16} />
            </button>
          )}
          {(page === 'home' || page === 'shared' || page === 'sessions') && (
            <Ranking
              key={d.mode + page}
              mode={page}
              data={d}
              open={open}
              all={() => go('sessions')}
              connect={connect}
            />
          )}
          {page === 'events' && <Events d={d} open={open} />}
          {page === 'settings' && (
            <section className="box settings">
              <h2>数据源与隐私</h2>
              <div className="opt">
                <Monitor />
                <div>
                  <b>{demo ? '离线示例' : d.home}</b>
                  <p>
                    {demo
                      ? '当前使用合成数据，没有读取本机会话。'
                      : (d.metadata ? '读取首行元数据' : '仅查文件属性') +
                        (d.titles ? ' · 显示索引标题' : ' · 不读取标题')}
                  </p>
                </div>
                <button className="secondary" onClick={connect}>
                  {demo ? '连接本机' : '更改范围'}
                </button>
              </div>
              {!demo && (
                <div className="opt">
                  <FlaskConical />
                  <div>
                    <b>断开本机</b>
                    <p>结束采样，清空本次监测数据，返回离线示例。</p>
                  </div>
                  <button className="secondary" onClick={() => setPanel('example')}>
                    返回示例
                  </button>
                </div>
              )}
              <div className="opt">
                <ScanLine />
                <div>
                  <b>扫描与归组详情</b>
                  <p>核对覆盖范围、未归组记录及诊断信息。</p>
                </div>
                <button className="secondary" onClick={() => setPanel('coverage')}>
                  查看详情
                </button>
              </div>
              <h2>监测与通知</h2>
              <div className="opt">
                <BellOff />
                <div>
                  <b>静音系统通知</b>
                  <p>仍保留事件记录。示例不会发送系统通知。</p>
                </div>
                <Toggle name="静音系统通知" value={d.muted} onChange={() => api().Mute()} />
              </div>
              <div className="opt">
                <Clock3 />
                <div>
                  <b>持续增长提醒</b>
                  <p>
                    每 15 秒采样，5 分钟净增达到所选值且末两分钟各增至少 {d.growth_mib / 8} MiB
                    时提醒。{demo ? '连接本机后可调整。' : '仅本次监测有效。'}
                  </p>
                </div>
                <select
                  disabled={demo}
                  aria-label="五分钟增长阈值"
                  value={d.growth_mib}
                  onChange={(e) => api().Rules(Number(e.target.value), 0)}
                >
                  {[128, 256, 512, 1024, 2048, 4096, 8192].map((n) => (
                    <option key={n} value={n}>
                      {n < 1024 ? n + ' MiB' : n / 1024 + ' GiB'}
                    </option>
                  ))}
                </select>
              </div>
              <div className="opt">
                <HardDrive />
                <div>
                  <b>卷空间提醒</b>
                  <p>连续两次低于所选值时提醒，恢复到 {d.low_gib + 2} GiB 以上时解除。</p>
                </div>
                <select
                  disabled={demo}
                  aria-label="可用空间阈值"
                  value={d.low_gib}
                  onChange={(e) => api().Rules(0, Number(e.target.value))}
                >
                  {[2, 5, 10, 20, 50, 100].map((n) => (
                    <option key={n} value={n}>
                      {n} GiB
                    </option>
                  ))}
                </select>
              </div>
              <div className="opt">
                <Inbox />
                <div>
                  <b>后台监测</b>
                  <p>右上角 × 完全退出应用。收到托盘后可单击图标恢复。</p>
                </div>
                <button className="secondary" onClick={() => setPanel('tray')}>
                  收到托盘
                </button>
              </div>
            </section>
          )}
        </div>
      </main>
      {(panel || active) && (
        <div
          className={'shade ' + (active || panel === 'coverage' ? 'dock' : '')}
          onMouseDown={(e) => {
            if (e.target === e.currentTarget) close()
          }}
        >
          <section
            className={'modal ' + (panel || '')}
            role="dialog"
            aria-modal="true"
            aria-label={panel ? panels[panel] : '详情'}
          >
            <div className="panel-title modal-top">
              <h2>
                {panel ? panels[panel] : active && isDB(active) ? '共享存储详情' : '会话详情'}
              </h2>
              <button className="icon x" onClick={close} title="关闭">
                <X size={19} />
              </button>
            </div>
            {active && <Details g={active} focus={detail?.focus} copy={copy} local={!demo} />}
            {panel === 'coverage' && <Coverage d={d} />}
            {panel === 'connect' && <Consent d={d} done={connected} />}
            {panel === 'report' && <Report d={d} copy={copy} />}
            {panel === 'tray' && (
              <>
                <p className="description">
                  {demo
                    ? '窗口将释放，示例不会读取本机数据。'
                    : d.paused
                      ? '窗口将释放，监测保持暂停。'
                      : '窗口将释放，本机监测会继续运行。'}
                  单击托盘图标回到概览，右击可完全退出。
                </p>
                <button className="primary fill" onClick={hide}>
                  收到托盘
                </button>
              </>
            )}
            {panel === 'example' && (
              <>
                <p className="description">
                  停止本机采样并清空当前窗口与事件记录。不会修改本机会话文件。
                </p>
                <button className="primary fill" onClick={() => switchExample('demo')}>
                  断开并返回示例
                </button>
              </>
            )}
          </section>
        </div>
      )}
      {toast && (
        <div className="toast" role="status">
          {toast}
        </div>
      )}
    </div>
  )
}

const root = createRoot(document.getElementById('root')!)
function mount() {
  if (window.go?.main?.App && window.runtime) {
    root.render(<App />)
    return
  }
  window.setTimeout(mount, 40)
}
mount()
