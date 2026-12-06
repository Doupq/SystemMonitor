<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { NetworkService } from '../bindings/changeme'
import type { NetworkInfo } from '../bindings/changeme/internal/model/models'

const interfaces = ref<NetworkInfo[]>([])
const loading = ref(true)
const errorMessage = ref('')
const lastUpdated = ref('')
let pollTimer: ReturnType<typeof setInterval> | undefined
let requestInFlight = false

const activeCount = computed(() => interfaces.value.filter(item => item.isUp).length)
const totalSendRate = computed(() => interfaces.value.reduce((sum, item) => sum + item.sendRate, 0))
const totalReceiveRate = computed(() => interfaces.value.reduce((sum, item) => sum + item.receiveRate, 0))

function formatBytes(value: number): string {
  if (!Number.isFinite(value) || value < 0) return '—'
  if (value < 1024) return `${value.toFixed(0)} B`
  if (value < 1024 ** 2) return `${(value / 1024).toFixed(1)} KB`
  if (value < 1024 ** 3) return `${(value / 1024 ** 2).toFixed(1)} MB`
  if (value < 1024 ** 4) return `${(value / 1024 ** 3).toFixed(2)} GB`
  return `${(value / 1024 ** 4).toFixed(2)} TB`
}

function formatRate(value: number): string {
  return `${formatBytes(value)}/s`
}

function formatFlags(flags: string[] | null): string {
  return flags?.length ? flags.join(' · ') : '—'
}

async function refreshNetworkInfo(): Promise<void> {
  if (requestInFlight) return
  requestInFlight = true

  try {
    const result = await NetworkService.GetNetworkInfo()
    interfaces.value = result ?? []
    errorMessage.value = ''
    lastUpdated.value = new Date().toLocaleTimeString()
  } catch (error) {
    errorMessage.value = error instanceof Error ? error.message : String(error)
  } finally {
    loading.value = false
    requestInFlight = false
  }
}

onMounted(() => {
  void refreshNetworkInfo()
  pollTimer = setInterval(() => void refreshNetworkInfo(), 1500)
})

onUnmounted(() => {
  if (pollTimer !== undefined) clearInterval(pollTimer)
})
</script>

<template>
  <main class="dashboard">
    <header class="topbar">
      <div class="brand">
        <div class="brand-mark">SM</div>
        <div>
          <p class="eyebrow">SYSTEM MONITOR</p>
          <h1>网络监控</h1>
        </div>
      </div>
      <div class="refresh-state">
        <span class="pulse"></span>
        <span>自动刷新 · 1.5 秒</span>
        <span v-if="lastUpdated" class="updated">更新于 {{ lastUpdated }}</span>
      </div>
    </header>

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
        <button class="refresh-button" type="button" :disabled="loading" @click="refreshNetworkInfo">
          立即刷新
        </button>
      </div>

      <div v-if="errorMessage" class="message error-message" role="alert">
        <strong>网络数据获取失败</strong>
        <span>{{ errorMessage }}</span>
      </div>
      <div v-else-if="loading" class="message">正在读取网络接口信息…</div>
      <div v-else-if="interfaces.length === 0" class="message">
        当前没有检测到网络接口。
      </div>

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
            <tr v-for="item in interfaces" :key="`${item.interfaceIndex}-${item.interfaceName}`">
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
        <span>接口标志：{{ interfaces.map(item => `${item.interfaceName}: ${formatFlags(item.flags)}`).join('　 |　 ') }}</span>
        <span>数据单位：字节</span>
      </div>
    </section>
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
button { font: inherit; }
.dashboard { width: min(1440px, 100%); margin: 0 auto; padding: 34px 38px 48px; }
.topbar { display: flex; justify-content: space-between; align-items: center; gap: 24px; margin-bottom: 30px; }
.brand { display: flex; align-items: center; gap: 15px; }
.brand-mark { display: grid; place-items: center; width: 46px; height: 46px; border: 1px solid #31476b; border-radius: 13px; color: #8bb8ff; background: linear-gradient(145deg, #1b3152, #111c30); font-size: 14px; font-weight: 800; letter-spacing: .06em; }
.eyebrow { margin: 0 0 5px; color: #7185a5; font-size: 10px; font-weight: 800; letter-spacing: .16em; }
h1, h2, p { margin-top: 0; }
h1 { margin-bottom: 0; font-size: 23px; letter-spacing: .02em; }
.refresh-state { display: flex; align-items: center; gap: 9px; color: #8fa0bb; font-size: 12px; }
.pulse, .status-dot { width: 7px; height: 7px; border-radius: 50%; background: #38d99a; box-shadow: 0 0 12px #38d99a80; }
.updated { margin-left: 12px; color: #64748b; }
.summary-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 16px; margin-bottom: 22px; }
.summary-card, .panel { border: 1px solid #202d42; border-radius: 16px; background: linear-gradient(145deg, #121d2eeb, #0e1726f5); box-shadow: 0 16px 40px #00000020; }
.summary-card { min-height: 142px; padding: 21px 23px; }
.summary-label { display: flex; align-items: center; gap: 8px; color: #8fa0bb; font-size: 12px; }
.summary-value { margin-top: 14px; color: #f0f5ff; font-size: 27px; font-weight: 700; letter-spacing: -.04em; }
.summary-unit { color: #71819b; font-size: 15px; font-weight: 500; }
.summary-foot { margin-top: 7px; color: #64748b; font-size: 11px; }
.direction { font-size: 16px; font-weight: 800; }
.upload { color: #e7b75d; }
.download { color: #5da9ff; }
.panel { padding: 23px 24px 18px; }
.panel-heading { display: flex; align-items: center; justify-content: space-between; margin-bottom: 20px; }
.panel-heading h2 { margin: 0; font-size: 17px; }
.refresh-button { padding: 8px 13px; border: 1px solid #314563; border-radius: 8px; color: #b7c9e5; background: #182840; cursor: pointer; font-size: 12px; }
.refresh-button:hover:not(:disabled) { border-color: #5488c9; background: #203858; }
.refresh-button:disabled { cursor: wait; opacity: .55; }
.message { padding: 34px 16px; color: #8292ab; text-align: center; font-size: 13px; }
.error-message { display: flex; flex-direction: column; gap: 8px; color: #f0a1a1; }
.error-message strong { color: #ffb5b5; }
.table-wrap { overflow-x: auto; }
table { width: 100%; border-collapse: collapse; white-space: nowrap; text-align: left; }
th { padding: 0 13px 13px; border-bottom: 1px solid #26344a; color: #7185a5; font-size: 10px; font-weight: 700; letter-spacing: .07em; }
td { padding: 16px 13px; border-bottom: 1px solid #1c293b; color: #b7c4d8; font-size: 12px; }
tbody tr:last-child td { border-bottom: 0; }
tbody tr:hover { background: #ffffff06; }
.interface-name { color: #e5edf9; font-weight: 650; }
.interface-index { margin-top: 4px; color: #62738d; font-size: 10px; }
.status { display: inline-flex; align-items: center; gap: 7px; padding: 5px 8px; border-radius: 20px; font-size: 10px; }
.status-up { color: #65dcb0; background: #153a32; }
.status-down { color: #9aa7ba; background: #293447; }
.status-down .status-dot { background: #77869d; box-shadow: none; }
.rate-cell { font-variant-numeric: tabular-nums; font-weight: 650; }
.upload-text { color: #e7b75d; }
.download-text { color: #70b5ff; }
.mono { color: #8295b2; font-family: Consolas, monospace; font-size: 11px; }
.panel-foot { display: flex; justify-content: space-between; gap: 16px; margin-top: 14px; padding-top: 13px; border-top: 1px solid #1c293b; color: #60718b; font-size: 10px; }
@media (max-width: 900px) {
  .dashboard { padding: 24px 18px; }
  .summary-grid { gap: 10px; }
  .summary-card { padding: 17px; }
  .summary-value { font-size: 22px; }
}
</style>
