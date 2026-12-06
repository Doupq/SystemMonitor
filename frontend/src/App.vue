<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { NetworkService, ProcessService } from '../bindings/changeme'
import type { NetworkInfo, ProcessInfo } from '../bindings/changeme/internal/model/models'

type DashboardTab = 'process' | 'network'
type ProcessSortKey = 'cpu' | 'memory' | 'name' | 'pid'

const activeTab = ref<DashboardTab>('process')

// Network monitoring
const interfaces = ref<NetworkInfo[]>([])
const networkLoading = ref(true)
const networkError = ref('')
const networkLastUpdated = ref('')
let networkPollTimer: ReturnType<typeof setInterval> | undefined
let networkRequestInFlight = false

const activeCount = computed(() => interfaces.value.filter(item => item.isUp).length)
const totalSendRate = computed(() => interfaces.value.reduce((sum, item) => sum + item.sendRate, 0))
const totalReceiveRate = computed(() => interfaces.value.reduce((sum, item) => sum + item.receiveRate, 0))

// Process monitoring
const processes = ref<ProcessInfo[]>([])
const processLoading = ref(true)
const processError = ref('')
const processLastUpdated = ref('')
const processSearch = ref('')
const processSort = ref<ProcessSortKey>('cpu')
const processSortDescending = ref(true)
const processStatusFilter = ref('all')
let processPollTimer: ReturnType<typeof setInterval> | undefined
let processRequestInFlight = false

const runningProcessCount = computed(() => processes.value.filter(item => item.status === 'running').length)
const suspendedProcessCount = computed(() => processes.value.filter(item => item.status === 'suspended').length)
const filteredProcesses = computed(() => {
  const keyword = processSearch.value.trim().toLocaleLowerCase()
  const result = processes.value.filter(item => {
    const matchesKeyword = !keyword ||
      item.name.toLocaleLowerCase().includes(keyword) ||
      String(item.pid).includes(keyword) ||
      item.executable.toLocaleLowerCase().includes(keyword) ||
      item.username.toLocaleLowerCase().includes(keyword)
    const matchesStatus = processStatusFilter.value === 'all' ||
      (processStatusFilter.value === 'unknown' ? item.status !== 'running' && item.status !== 'suspended' : item.status === processStatusFilter.value)
    return matchesKeyword && matchesStatus
  })

  result.sort((a, b) => {
    let comparison = 0
    if (processSort.value === 'cpu') comparison = a.cpuPercent - b.cpuPercent
    else if (processSort.value === 'memory') comparison = a.memoryBytes - b.memoryBytes
    else if (processSort.value === 'name') comparison = a.name.localeCompare(b.name)
    else comparison = a.pid - b.pid
    return processSortDescending.value ? -comparison : comparison
  })
  return result
})

function formatBytes(value: number): string {
  if (!Number.isFinite(value) || value < 0) return '—'
  if (value < 1024) return value.toFixed(0) + ' B'
  if (value < 1024 ** 2) return (value / 1024).toFixed(1) + ' KB'
  if (value < 1024 ** 3) return (value / 1024 ** 2).toFixed(1) + ' MB'
  if (value < 1024 ** 4) return (value / 1024 ** 3).toFixed(2) + ' GB'
  return (value / 1024 ** 4).toFixed(2) + ' TB'
}

function formatRate(value: number): string {
  return formatBytes(value) + '/s'
}

function formatFlags(flags: string[] | null): string {
  return flags?.length ? flags.join(' · ') : '—'
}

function formatPercent(value: number): string {
  return Number.isFinite(value) ? value.toFixed(1) + '%' : '—'
}

function statusLabel(status: string): string {
  if (status === 'running') return '运行中'
  if (status === 'suspended') return '已挂起'
  return '未知'
}

function respondingLabel(value: boolean | null): string {
  if (value === true) return '正常'
  if (value === false) return '无响应'
  return '—'
}

function setProcessSort(key: ProcessSortKey): void {
  if (processSort.value === key) {
    processSortDescending.value = !processSortDescending.value
  } else {
    processSort.value = key
    processSortDescending.value = key !== 'name'
  }
}

async function refreshNetworkInfo(): Promise<void> {
  if (networkRequestInFlight) return
  networkRequestInFlight = true

  try {
    const result = await NetworkService.GetNetworkInfo()
    interfaces.value = result ?? []
    networkError.value = ''
    networkLastUpdated.value = new Date().toLocaleTimeString()
  } catch (error) {
    networkError.value = error instanceof Error ? error.message : String(error)
  } finally {
    networkLoading.value = false
    networkRequestInFlight = false
  }
}

async function refreshProcessInfo(): Promise<void> {
  if (processRequestInFlight) return
  processRequestInFlight = true

  try {
    const result = await ProcessService.GetProcessInfo()
    processes.value = result ?? []
    processError.value = ''
    processLastUpdated.value = new Date().toLocaleTimeString()
  } catch (error) {
    processError.value = error instanceof Error ? error.message : String(error)
  } finally {
    processLoading.value = false
    processRequestInFlight = false
  }
}

onMounted(() => {
  void refreshProcessInfo()
  void refreshNetworkInfo()
  processPollTimer = setInterval(() => void refreshProcessInfo(), 2000)
  networkPollTimer = setInterval(() => void refreshNetworkInfo(), 1500)
})

onUnmounted(() => {
  if (processPollTimer !== undefined) clearInterval(processPollTimer)
  if (networkPollTimer !== undefined) clearInterval(networkPollTimer)
})
</script>

<template>
  <main class="dashboard">
    <header class="topbar">
      <div class="brand">
        <div class="brand-mark">SM</div>
        <div>
          <p class="eyebrow">SYSTEM MONITOR</p>
          <h1>系统监控</h1>
        </div>
      </div>
      <nav class="main-nav" aria-label="监控模块">
        <button type="button" :class="{ active: activeTab === 'process' }" @click="activeTab = 'process'">
          <span class="nav-icon">▦</span> 进程监控
        </button>
        <button type="button" :class="{ active: activeTab === 'network' }" @click="activeTab = 'network'">
          <span class="nav-icon">⌁</span> 网络监控
        </button>
      </nav>
      <div class="refresh-state">
        <span class="pulse"></span>
        <span>{{ activeTab === 'process' ? '进程自动刷新 · 2 秒' : '网络自动刷新 · 1.5 秒' }}</span>
        <span v-if="activeTab === 'process' && processLastUpdated" class="updated">更新于 {{ processLastUpdated }}</span>
        <span v-if="activeTab === 'network' && networkLastUpdated" class="updated">更新于 {{ networkLastUpdated }}</span>
      </div>
    </header>

    <template v-if="activeTab === 'process'">
      <section class="summary-grid" aria-label="进程汇总">
        <article class="summary-card">
          <div class="summary-label">进程总数</div>
          <div class="summary-value">{{ processes.length }}</div>
          <div class="summary-foot">当前系统检测到的进程</div>
        </article>
        <article class="summary-card">
          <div class="summary-label"><span class="status-indicator running"></span> 运行中</div>
          <div class="summary-value">{{ runningProcessCount }}</div>
          <div class="summary-foot">当前未处于整体挂起状态</div>
        </article>
        <article class="summary-card">
          <div class="summary-label"><span class="status-indicator suspended"></span> 已挂起</div>
          <div class="summary-value">{{ suspendedProcessCount }}</div>
          <div class="summary-foot">检测到线程处于挂起状态</div>
        </article>
      </section>

      <section class="panel">
        <div class="panel-heading process-heading">
          <div>
            <p class="eyebrow">RUNNING PROCESSES</p>
            <h2>进程列表 <span class="result-count">{{ filteredProcesses.length }} / {{ processes.length }}</span></h2>
          </div>
          <button class="refresh-button" type="button" :disabled="processLoading" @click="refreshProcessInfo">
            立即刷新
          </button>
        </div>

        <div class="toolbar">
          <label class="search-box">
            <span>⌕</span>
            <input v-model="processSearch" type="search" placeholder="搜索进程名称、PID、路径或用户…" />
            <kbd>搜索</kbd>
          </label>
          <select v-model="processStatusFilter" class="filter-select" aria-label="按进程状态筛选">
            <option value="all">所有状态</option>
            <option value="running">运行中</option>
            <option value="suspended">已挂起</option>
            <option value="unknown">未知状态</option>
          </select>
          <span class="sort-hint">点击表头排序</span>
        </div>

        <div v-if="processError" class="message error-message" role="alert">
          <strong>进程数据获取失败</strong>
          <span>{{ processError }}</span>
        </div>
        <div v-else-if="processLoading" class="message">正在读取系统进程信息…</div>
        <div v-else-if="processes.length === 0" class="message">当前没有检测到进程信息。</div>
        <div v-else-if="filteredProcesses.length === 0" class="message">没有符合当前搜索或筛选条件的进程。</div>

        <div v-else class="table-wrap process-table-wrap">
          <table class="process-table">
            <thead>
              <tr>
                <th><button class="sort-button" type="button" @click="setProcessSort('name')">进程名称 {{ processSort === 'name' ? (processSortDescending ? '↓' : '↑') : '↕' }}</button></th>
                <th><button class="sort-button" type="button" @click="setProcessSort('pid')">PID {{ processSort === 'pid' ? (processSortDescending ? '↓' : '↑') : '↕' }}</button></th>
                <th><button class="sort-button" type="button" @click="setProcessSort('cpu')">CPU 使用率 {{ processSort === 'cpu' ? (processSortDescending ? '↓' : '↑') : '↕' }}</button></th>
                <th><button class="sort-button" type="button" @click="setProcessSort('memory')">内存占用 {{ processSort === 'memory' ? (processSortDescending ? '↓' : '↑') : '↕' }}</button></th>
                <th>内存比例</th>
                <th>状态</th>
                <th>窗口响应</th>
                <th>用户</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="item in filteredProcesses" :key="item.pid + '-' + item.createTime">
                <td class="process-name-cell">
                  <div class="interface-name">{{ item.name || '未知进程' }}</div>
                  <div class="process-path" :title="item.executable">{{ item.executable || '可执行文件路径不可用' }}</div>
                </td>
                <td class="pid-cell">{{ item.pid }}</td>
                <td class="metric-cell cpu-metric">{{ formatPercent(item.cpuPercent) }}</td>
                <td class="metric-cell">{{ formatBytes(item.memoryBytes) }}</td>
                <td class="metric-cell">
                  <div class="memory-progress">
                    <span>{{ formatPercent(item.memoryPercent) }}</span>
                    <div class="progress-track"><i :style="{ width: Math.max(0, Math.min(100, item.memoryPercent)) + '%' }"></i></div>
                  </div>
                </td>
                <td>
                  <span class="status" :class="item.status === 'running' ? 'status-up' : item.status === 'suspended' ? 'status-suspended' : 'status-unknown'">
                    <span class="status-dot"></span>{{ statusLabel(item.status) }}
                  </span>
                </td>
                <td :class="item.isResponding === false ? 'not-responding' : 'responding'">{{ respondingLabel(item.isResponding) }}</td>
                <td class="user-cell">{{ item.username || '—' }}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-if="processes.length > 0" class="panel-foot">
          <span>CPU 为采样计算值；内存为进程工作集（RSS）</span>
          <span>自动刷新间隔：2 秒</span>
        </div>
      </section>
    </template>

    <template v-else>
      <section class="summary-grid" aria-label="网络汇总">
        <article class="summary-card">
          <div class="summary-label">活动网卡</div>
          <div class="summary-value">{{ activeCount }}<span class="summary-unit"> / {{ interfaces.length }}</span></div>
          <div class="summary-foot">当前已启用的网络接口</div>
        </article>
        <article class="summary-card">
          <div class="summary-label"><span class="direction upload">↑</span> 总上传速度</div>
          <div class="summary-value">{{ formatRate(totalSendRate) }}</div>
          <div class="summary-foot">所有网卡发送速率之和</div>
        </article>
        <article class="summary-card">
          <div class="summary-label"><span class="direction download">↓</span> 总下载速度</div>
          <div class="summary-value">{{ formatRate(totalReceiveRate) }}</div>
          <div class="summary-foot">所有网卡接收速率之和</div>
        </article>
      </section>

      <section class="panel">
        <div class="panel-heading">
          <div>
            <p class="eyebrow">NETWORK INTERFACES</p>
            <h2>网络接口</h2>
          </div>
          <button class="refresh-button" type="button" :disabled="networkLoading" @click="refreshNetworkInfo">
            立即刷新
          </button>
        </div>

        <div v-if="networkError" class="message error-message" role="alert">
          <strong>网络数据获取失败</strong>
          <span>{{ networkError }}</span>
        </div>
        <div v-else-if="networkLoading" class="message">正在读取网络接口信息…</div>
        <div v-else-if="interfaces.length === 0" class="message">当前没有检测到网络接口。</div>

        <div v-else class="table-wrap">
          <table>
            <thead>
              <tr>
                <th>接口</th>
                <th>状态</th>
                <th>实时上传</th>
                <th>实时下载</th>
                <th>累计发送</th>
                <th>累计接收</th>
                <th>MAC 地址</th>
                <th>MTU</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="item in interfaces" :key="item.interfaceIndex + '-' + item.interfaceName">
                <td>
                  <div class="interface-name">{{ item.interfaceName }}</div>
                  <div class="interface-index">接口索引 {{ item.interfaceIndex }}</div>
                </td>
                <td>
                  <span class="status" :class="item.isUp ? 'status-up' : 'status-down'">
                    <span class="status-dot"></span>{{ item.isUp ? '已连接' : '已断开' }}
                  </span>
                </td>
                <td class="rate-cell upload-text">↑ {{ formatRate(item.sendRate) }}</td>
                <td class="rate-cell download-text">↓ {{ formatRate(item.receiveRate) }}</td>
                <td>{{ formatBytes(item.bytesSent) }}</td>
                <td>{{ formatBytes(item.bytesRecv) }}</td>
                <td class="mono">{{ item.hardwareAddr || '—' }}</td>
                <td>{{ item.mtu || '—' }}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-if="interfaces.length > 0" class="panel-foot">
          <span>接口标志：{{ interfaces.map(item => item.interfaceName + ': ' + formatFlags(item.flags)).join('　 |　 ') }}</span>
          <span>数据单位：字节</span>
        </div>
      </section>
    </template>
  </main>
</template>

<style>
:root {
  color: #e8edf7;
  background: #090d17;
  font-family: Inter, "Segoe UI", "Microsoft YaHei", sans-serif;
  font-synthesis: none;
  text-rendering: optimizeLegibility;
}
* { box-sizing: border-box; }
body { margin: 0; min-width: 760px; min-height: 100vh; background: radial-gradient(ellipse at 15% 0%, #17243c 0, #0b1220 38%, #090d17 75%); }
button, input, select { font: inherit; }
.dashboard { width: min(1440px, 100%); margin: 0 auto; padding: 30px 34px 44px; }
.topbar { display: flex; justify-content: space-between; align-items: center; gap: 20px; margin-bottom: 27px; }
.brand { display: flex; align-items: center; gap: 15px; flex-shrink: 0; }
.brand-mark { display: grid; place-items: center; width: 46px; height: 46px; border: 1px solid #31476b; border-radius: 13px; color: #8bb8ff; background: linear-gradient(145deg, #1b3152, #111c30); font-size: 14px; font-weight: 800; letter-spacing: .06em; }
.eyebrow { margin: 0 0 5px; color: #7185a5; font-size: 10px; font-weight: 800; letter-spacing: .16em; }
h1, h2, p { margin-top: 0; }
h1 { margin-bottom: 0; font-size: 23px; letter-spacing: .02em; }
.main-nav { display: flex; align-items: center; gap: 5px; padding: 5px; border: 1px solid #202d42; border-radius: 11px; background: #0e1726; }
.main-nav button { display: flex; align-items: center; gap: 8px; padding: 9px 15px; border: 0; border-radius: 7px; color: #8292ab; background: transparent; cursor: pointer; font-size: 12px; transition: .15s ease; }
.main-nav button:hover { color: #d8e5f8; background: #1a2a40; }
.main-nav button.active { color: #dceaff; background: #203958; box-shadow: inset 0 0 0 1px #36577f; }
.nav-icon { color: #8bb8ff; font-size: 17px; line-height: 12px; }
.refresh-state { display: flex; align-items: center; gap: 9px; color: #8fa0bb; font-size: 11px; white-space: nowrap; }
.pulse, .status-dot { width: 7px; height: 7px; border-radius: 50%; background: #38d99a; box-shadow: 0 0 12px #38d99a80; flex: 0 0 auto; }
.updated { margin-left: 5px; color: #64748b; }
.summary-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 16px; margin-bottom: 20px; }
.summary-card, .panel { border: 1px solid #202d42; border-radius: 16px; background: linear-gradient(145deg, #121d2eeb, #0e1726f5); box-shadow: 0 16px 40px #00000020; }
.summary-card { min-height: 136px; padding: 20px 22px; }
.summary-label { display: flex; align-items: center; gap: 8px; color: #8fa0bb; font-size: 12px; }
.summary-value { margin-top: 14px; color: #f0f5ff; font-size: 27px; font-weight: 700; letter-spacing: -.04em; }
.summary-unit { color: #71819b; font-size: 15px; font-weight: 500; }
.summary-foot { margin-top: 7px; color: #64748b; font-size: 11px; }
.direction { font-size: 16px; font-weight: 800; }
.upload { color: #e7b75d; }
.download { color: #5da9ff; }
.status-indicator { width: 7px; height: 7px; border-radius: 50%; }
.status-indicator.running { background: #38d99a; box-shadow: 0 0 10px #38d99a70; }
.status-indicator.suspended { background: #e7b75d; }
.panel { padding: 22px 23px 17px; }
.panel-heading { display: flex; align-items: center; justify-content: space-between; margin-bottom: 18px; }
.panel-heading h2 { margin: 0; font-size: 17px; }
.result-count { margin-left: 8px; color: #6f829e; font-size: 11px; font-weight: 500; }
.refresh-button { padding: 8px 13px; border: 1px solid #314563; border-radius: 8px; color: #b7c9e5; background: #182840; cursor: pointer; font-size: 12px; }
.refresh-button:hover:not(:disabled) { border-color: #5488c9; background: #203858; }
.refresh-button:disabled { cursor: wait; opacity: .55; }
.toolbar { display: flex; align-items: center; gap: 10px; margin-bottom: 16px; }
.search-box { display: flex; align-items: center; gap: 9px; width: min(440px, 55%); padding: 0 11px; border: 1px solid #2a3b54; border-radius: 8px; background: #0b1422; color: #8195b2; }
.search-box > span { font-size: 19px; }
.search-box input { width: 100%; height: 36px; border: 0; outline: 0; color: #dce7f7; background: transparent; font-size: 12px; }
.search-box input::placeholder { color: #61738d; }
.search-box kbd { color: #61738d; font-size: 10px; white-space: nowrap; }
.filter-select { height: 38px; padding: 0 30px 0 11px; border: 1px solid #2a3b54; border-radius: 8px; color: #b7c9e5; background: #0b1422; font-size: 11px; outline: 0; }
.sort-hint { margin-left: auto; color: #61738d; font-size: 10px; }
.message { padding: 34px 16px; color: #8292ab; text-align: center; font-size: 13px; }
.error-message { display: flex; flex-direction: column; gap: 8px; color: #f0a1a1; }
.error-message strong { color: #ffb5b5; }
.table-wrap { overflow-x: auto; }
table { width: 100%; border-collapse: collapse; white-space: nowrap; text-align: left; }
th { padding: 0 13px 13px; border-bottom: 1px solid #26344a; color: #7185a5; font-size: 10px; font-weight: 700; letter-spacing: .07em; }
td { padding: 15px 13px; border-bottom: 1px solid #1c293b; color: #b7c4d8; font-size: 12px; }
tbody tr:last-child td { border-bottom: 0; }
tbody tr:hover { background: #ffffff06; }
.interface-name { color: #e5edf9; font-weight: 650; }
.interface-index { margin-top: 4px; color: #62738d; font-size: 10px; }
.process-table { min-width: 1000px; }
.process-table th { padding-top: 3px; }
.process-table td { padding-top: 12px; padding-bottom: 12px; }
.process-name-cell { max-width: 270px; }
.process-path { overflow: hidden; max-width: 260px; margin-top: 4px; color: #647894; font-family: Consolas, monospace; font-size: 10px; text-overflow: ellipsis; }
.pid-cell { color: #8fa4c2; font-family: Consolas, monospace; font-variant-numeric: tabular-nums; }
.metric-cell { font-variant-numeric: tabular-nums; }
.cpu-metric { color: #e7c078; font-weight: 650; }
.sort-button { padding: 0; border: 0; color: inherit; background: transparent; cursor: pointer; font-size: inherit; font-weight: inherit; letter-spacing: inherit; }
.sort-button:hover { color: #b8d4fa; }
.memory-progress { display: flex; align-items: center; gap: 9px; min-width: 105px; }
.memory-progress > span { min-width: 42px; }
.progress-track { overflow: hidden; width: 48px; height: 4px; border-radius: 5px; background: #29374b; }
.progress-track i { display: block; height: 100%; border-radius: inherit; background: #5da9ff; }
.status { display: inline-flex; align-items: center; gap: 7px; padding: 5px 8px; border-radius: 20px; font-size: 10px; }
.status-up { color: #65dcb0; background: #153a32; }
.status-down { color: #9aa7ba; background: #293447; }
.status-down .status-dot { background: #77869d; box-shadow: none; }
.status-suspended { color: #e8bd70; background: #3b3020; }
.status-suspended .status-dot { background: #e7b75d; box-shadow: none; }
.status-unknown { color: #aab6c8; background: #293447; }
.status-unknown .status-dot { background: #8492a6; box-shadow: none; }
.responding { color: #65dcb0; }
.not-responding { color: #f09a9a; }
.user-cell { color: #8799b3; }
.rate-cell { font-variant-numeric: tabular-nums; font-weight: 650; }
.upload-text { color: #e7b75d; }
.download-text { color: #70b5ff; }
.mono { color: #8295b2; font-family: Consolas, monospace; font-size: 11px; }
.panel-foot { display: flex; justify-content: space-between; gap: 16px; margin-top: 13px; padding-top: 12px; border-top: 1px solid #1c293b; color: #60718b; font-size: 10px; }
@media (max-width: 1120px) {
  .topbar { flex-wrap: wrap; }
  .refresh-state { margin-left: auto; }
}
@media (max-width: 900px) {
  .dashboard { padding: 22px 16px; }
  .summary-grid { gap: 10px; }
  .summary-card { padding: 16px; }
  .summary-value { font-size: 22px; }
  .toolbar { flex-wrap: wrap; }
  .search-box { width: 100%; }
  .sort-hint { display: none; }
}
</style>
