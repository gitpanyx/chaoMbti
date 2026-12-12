<template>
  <view class="chat-container">
    <!-- 今日剩余额度 -->
    <view v-if="quota" class="quota-bar">
      <view class="quota-track">
        <view class="quota-fill" :class="{ warn: quota.degraded }" :style="{ width: quota.percent + '%' }"></view>
      </view>
      <text class="quota-text">{{ quotaText }}</text>
    </view>

    <!-- 消息列表 -->
    <scroll-view
      class="chat-messages"
      scroll-y
      scroll-with-animation
      :scroll-into-view="scrollIntoViewId"
    >
      <view
        v-for="(msg, idx) in messages"
        :key="idx"
        class="msg-row"
        :class="msg.role"
      >
        <view class="bubble">
          <!-- 思考过程 -->
          <view
            v-if="msg.reasoning"
            class="reasoning-wrap"
            :class="{ expanded: msg.reasoningExpanded }"
            @tap="msg.reasoningExpanded = !msg.reasoningExpanded"
          >
            <view class="reasoning-header">
              <text class="reasoning-icon">🧠</text>
              <text class="reasoning-label">思考过程</text>
              <text class="reasoning-arrow">{{ msg.reasoningExpanded ? '▾' : '▸' }}</text>
            </view>
            <view class="reasoning-content" v-show="msg.reasoningExpanded">
              <text>{{ msg.reasoning }}</text>
            </view>
          </view>
          <rich-text v-if="msg.role === 'assistant'" :nodes="msg.html"></rich-text>
          <text v-else>{{ msg.content }}</text>
        </view>
      </view>

      <!-- 流式输出中的气泡 -->
      <view v-if="streaming" class="msg-row assistant">
        <view class="bubble">
          <!-- 流式思考过程 -->
          <view v-if="streamReasoning" class="reasoning-wrap expanded">
            <view class="reasoning-header" @tap="toggleStreamReasoning">
              <text class="reasoning-icon">🧠</text>
              <text class="reasoning-label">思考过程</text>
              <text class="reasoning-arrow">{{ streamReasoningExpanded ? '▾' : '▸' }}</text>
            </view>
            <view class="reasoning-content" v-show="streamReasoningExpanded">
              <text>{{ streamReasoning }}</text>
            </view>
          </view>
          <rich-text :nodes="streamHtml"></rich-text>
        </view>
      </view>

      <view id="bottom-anchor" class="bottom-spacer"></view>
    </scroll-view>

    <!-- 输入栏 -->
    <view class="input-bar">
      <!-- 深度思考开关 -->
      <view
        class="thinking-toggle"
        :class="{ active: deepThinking }"
        @tap="deepThinking = !deepThinking"
      >
        <text class="thinking-icon">🧠</text>
        <text class="thinking-text">深度思考</text>
      </view>

      <textarea
        class="input-field"
        v-model="inputText"
        placeholder="输入消息，Enter 发送..."
        placeholder-style="color:#666"
        :disabled="loading"
        :auto-height="true"
        :maxlength="2000"
        @confirm="send"
      />
      <button
        class="send-btn"
        @tap="send"
        :disabled="loading || !inputText.trim()"
      >
        发送
      </button>
    </view>
  </view>
</template>

<script setup>
import { ref, computed, nextTick, onMounted } from 'vue'
import { BASE_URL } from '@/utils/request.js'
import { fetchQuota } from '@/utils/quota.js'

const API_URL = BASE_URL + '/api/v1/chat'

const messages = ref([])
const inputText = ref('')
const loading = ref(false)
const deepThinking = ref(false)
const streaming = ref(false)
const streamHtml = ref('')
const scrollIntoViewId = ref('')

// 今日剩余额度
const quota = ref(null)
const quotaText = computed(() => {
  if (!quota.value) return ''
  return `今日剩余额度 ¥${quota.value.remaining.toFixed(2)} / ¥${quota.value.budget.toFixed(2)}`
})

async function refreshQuota() {
  quota.value = await fetchQuota()
}

// 流式状态
let streamContent = ''
let streamReasoningRef = ref('')
const streamReasoning = streamReasoningRef
const streamReasoningExpanded = ref(true)

// 轻量 Markdown 渲染器，兼容小程序 JS 引擎
function renderMarkdown(text) {
  let html = escapeHtml(text)
  const blocks = html.split('\n')
  const result = []
  let inCodeBlock = false
  let codeLines = []

  for (let i = 0; i < blocks.length; i++) {
    const line = blocks[i]

    // 代码块
    if (/^```/.test(line)) {
      if (!inCodeBlock) {
        inCodeBlock = true
        codeLines = []
        continue
      } else {
        inCodeBlock = false
        const code = codeLines.join('\n')
        result.push(`<pre><code>${code}</code></pre>`)
        continue
      }
    }

    if (inCodeBlock) {
      codeLines.push(line)
      continue
    }

    // 标题
    const hMatch = line.match(/^(#{1,6})\s+(.+)$/)
    if (hMatch) {
      const level = hMatch[1].length
      result.push(`<h${level}>${parseInline(hMatch[2])}</h${level}>`)
      continue
    }

    // 空行
    if (line.trim() === '') {
      result.push('<br>')
      continue
    }

    // 无序列表
    if (/^[\-\*\+]\s/.test(line)) {
      result.push(`<li>${parseInline(line.replace(/^[\-\*\+]\s+/, ''))}</li>`)
      continue
    }

    // 有序列表
    const olMatch = line.match(/^(\d+)\.\s+(.+)$/)
    if (olMatch) {
      result.push(`<li>${parseInline(olMatch[2])}</li>`)
      continue
    }

    // 普通段落
    result.push(`<p>${parseInline(line)}</p>`)
  }

  // 未闭合的代码块
  if (inCodeBlock && codeLines.length > 0) {
    result.push(`<pre><code>${codeLines.join('\n')}</code></pre>`)
  }

  return result.join('')
}

// 行内元素解析
function parseInline(text) {
  let t = text

  // 粗斜体 ***text***
  t = t.replace(/\*\*\*(.+?)\*\*\*/g, '<strong><em>$1</em></strong>')

  // 粗体 **text**
  t = t.replace(/\*\*(.+?)\*\*/g, '<strong>$1</strong>')

  // 斜体 *text*
  t = t.replace(/\*(.+?)\*/g, '<em>$1</em>')

  // 行内代码 `code`
  t = t.replace(/`([^`]+)`/g, '<code>$1</code>')

  // 链接 [text](url)
  t = t.replace(/\[([^\]]+)\]\(([^)]+)\)/g, '<a href="$2">$1</a>')

  return t
}

function escapeHtml(text) {
  return text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
}

function scrollToBottom() {
  scrollIntoViewId.value = ''
  nextTick(() => {
    scrollIntoViewId.value = 'bottom-anchor'
  })
}

function updateStreamHtml(content) {
  streamHtml.value = renderMarkdown(content)
  scrollToBottom()
}

function toggleStreamReasoning() {
  streamReasoningExpanded.value = !streamReasoningExpanded.value
}

async function send() {
  const text = inputText.value.trim()
  if (!text || loading.value) return

  inputText.value = ''
  loading.value = true
  streaming.value = false
  streamContent = ''
  streamReasoningRef.value = ''
  streamHtml.value = ''

  messages.value.push({
    role: 'user',
    content: text,
    html: ''
  })
  scrollToBottom()

  try {
    const systemInfo = uni.getSystemInfoSync()
    const useStream = systemInfo.platform === 'devtools'

    if (useStream) {
      await sendStream()
    } else {
      await sendNonStream()
    }
  } catch (err) {
    handleError(err.message || '未知错误')
  } finally {
    // 服务端在响应结束后才写入用量，稍作延迟再刷新额度
    setTimeout(refreshQuota, 400)
  }
}

// 流式请求：开发者工具使用 enableChunked，边收边渲染
async function sendStream() {
  return new Promise((resolve, reject) => {
    streaming.value = true
    streamContent = ''
    streamReasoningRef.value = ''
    streamHtml.value = ''
    streamReasoningExpanded.value = true

    const requestTask = uni.request({
      url: API_URL,
      method: 'POST',
      enableChunked: true,
      header: { 'Content-Type': 'application/json' },
      data: {
        stream: true,
        deep_thinking: deepThinking.value,
        messages: messages.value.map(m => ({
          role: m.role,
          content: m.content
        }))
      },
      success: () => {
        finishStream()
        resolve()
      },
      fail: (err) => {
        streaming.value = false
        loading.value = false
        reject(new Error(err.errMsg || '请求失败'))
      }
    })

    requestTask.onChunkReceived((res) => {
      try {
        const uint8Array = new Uint8Array(res.data)
        const text = new TextDecoder('utf-8').decode(uint8Array)
        const lines = text.split('\n')
        for (const line of lines) {
          const trimmed = line.trim()
          if (!trimmed) continue
          try {
            const chunk = JSON.parse(trimmed)
            if (chunk.r) {
              streamReasoningRef.value += chunk.r
            }
            if (chunk.c) {
              streamContent += chunk.c
              updateStreamHtml(streamContent)
            }
            if (chunk.done) {
              finishStream()
              resolve()
            }
            if (chunk.err) {
              streaming.value = false
              loading.value = false
              reject(new Error(chunk.err))
            }
            // 额度耗尽 / 限流等错误以 JSON 返回（含 code/msg）
            if (chunk.code || chunk.msg || chunk.error) {
              streaming.value = false
              loading.value = false
              reject(new Error(chunk.msg || chunk.error || `HTTP ${chunk.code}`))
            }
          } catch (e) {
            // 忽略非 JSON 行
          }
        }
      } catch (e) {
        // 解码失败忽略
      }
    })
  })
}

// 非流式请求：真机使用，一次性获取完整回复
async function sendNonStream() {
  const { statusCode, data } = await uni.request({
    url: API_URL,
    method: 'POST',
    timeout: 120000,
    header: { 'Content-Type': 'application/json' },
    data: {
      stream: false,
      deep_thinking: deepThinking.value,
      messages: messages.value.map(m => ({
        role: m.role,
        content: m.content
      }))
    }
  })

  if (statusCode !== 200) {
    throw new Error(data?.msg || data?.error || `HTTP ${statusCode}`)
  }

  const reply = data.choices?.[0]?.message?.content || ''
  const reasoning = data.choices?.[0]?.message?.reasoning_content || ''
  if (reply) {
    messages.value.push({
      role: 'assistant',
      content: reply,
      html: renderMarkdown(reply),
      reasoning: reasoning || undefined,
      reasoningExpanded: !!reasoning
    })
    scrollToBottom()
  }
  streaming.value = false
  loading.value = false
}

// 流式结束：将 streamContent 固化到消息列表
function finishStream() {
  if (streamContent) {
    const reasoning = streamReasoningRef.value || ''
    messages.value.push({
      role: 'assistant',
      content: streamContent,
      html: renderMarkdown(streamContent),
      reasoning: reasoning || undefined,
      reasoningExpanded: !!reasoning
    })
    scrollToBottom()
  }
  streaming.value = false
  loading.value = false
  streamContent = ''
  streamReasoningRef.value = ''
  streamHtml.value = ''
}

function handleError(errMsg) {
  streamContent = ''
  streaming.value = false
  loading.value = false
  messages.value.push({
    role: 'assistant',
    content: errMsg,
    html: `<span style="color:#f87171">错误: ${escapeHtml(errMsg)}</span>`
  })
  scrollToBottom()
  uni.showToast({
    title: errMsg,
    icon: 'none',
    duration: 2000
  })
}

onMounted(() => {
  messages.value.push({
    role: 'assistant',
    content: '你好！我是 DeepSeek AI 助手，有什么可以帮你的？',
    html: '<p>你好！我是 DeepSeek AI 助手，有什么可以帮你的？</p>'
  })
  refreshQuota()
})
</script>

<style lang="scss" scoped>
.chat-container {
  display: flex;
  flex-direction: column;
  height: 100vh;
  background: #1a1a2e;
}

/* 今日剩余额度 */
.quota-bar {
  padding: 12rpx 24rpx;
  background: #16213e;
  border-bottom: 1px solid #0f3460;
  flex-shrink: 0;
}

.quota-track {
  height: 8rpx;
  border-radius: 4rpx;
  background: #0f3460;
  overflow: hidden;
}

.quota-fill {
  height: 100%;
  width: 0;
  border-radius: 4rpx;
  background: #22c55e;
  transition: width 0.3s;
}

.quota-fill.warn {
  background: #f59e0b;
}

.quota-text {
  display: block;
  margin-top: 8rpx;
  font-size: 22rpx;
  color: #94a3b8;
}

.chat-messages {
  flex: 1;
  padding: 20rpx 24rpx;
  box-sizing: border-box;
  height: 100%;
}

.bottom-spacer {
  height: 20rpx;
}

.msg-row {
  display: flex;
  margin-bottom: 24rpx;
  animation: fadeIn 0.3s ease;
}

.msg-row.user {
  justify-content: flex-end;
}

.msg-row.assistant {
  justify-content: flex-start;
}

.bubble {
  max-width: 85%;
  padding: 20rpx 28rpx;
  border-radius: 24rpx;
  line-height: 1.7;
  word-break: break-word;
  font-size: 28rpx;
}

.msg-row.user .bubble {
  background: #2563eb;
  color: #fff;
  border-bottom-right-radius: 6rpx;
}

.msg-row.assistant .bubble {
  background: #2a2a3e;
  color: #d4d4d8;
  border-bottom-left-radius: 6rpx;
}

/* 思考过程 */
.reasoning-wrap {
  margin-bottom: 20rpx;
  padding: 16rpx 20rpx;
  background: rgba(147, 51, 234, 0.08);
  border-left: 6rpx solid #9333ea;
  border-radius: 8rpx;
}

.reasoning-header {
  display: flex;
  align-items: center;
  gap: 8rpx;
}

.reasoning-icon {
  font-size: 32rpx;
}

.reasoning-label {
  font-size: 26rpx;
  color: #c084fc;
  flex: 1;
}

.reasoning-arrow {
  font-size: 24rpx;
  color: #a78bfa;
}

.reasoning-content {
  margin-top: 12rpx;
  font-size: 24rpx;
  color: #a5b4fc;
  line-height: 1.6;
  white-space: pre-wrap;
}

/* 深度思考开关 */
.thinking-toggle {
  display: flex;
  align-items: center;
  gap: 8rpx;
  padding: 8rpx 16rpx;
  border-radius: 24rpx;
  background: #0f3460;
  border: 2rpx solid #1a4a7a;
  transition: all 0.2s;
  flex-shrink: 0;
}

.thinking-toggle.active {
  background: #9333ea;
  border-color: #a78bfa;
}

.thinking-icon {
  font-size: 28rpx;
}

.thinking-text {
  font-size: 24rpx;
  color: #d4d4d8;
  white-space: nowrap;
}

.thinking-toggle.active .thinking-text {
  color: #fff;
}

@keyframes blink {
  50% { opacity: 0; }
}

@keyframes fadeIn {
  from { opacity: 0; transform: translateY(12rpx); }
  to { opacity: 1; transform: translateY(0); }
}

.input-bar {
  display: flex;
  gap: 12rpx;
  padding: 16rpx 20rpx;
  padding-bottom: calc(16rpx + env(safe-area-inset-bottom));
  background: #16213e;
  border-top: 1px solid #0f3460;
  align-items: flex-end;
}

.input-field {
  flex: 1;
  background: #0f3460;
  border: 1px solid #1a4a7a;
  border-radius: 16rpx;
  color: #e0e0e0;
  padding: 16rpx 24rpx;
  font-size: 28rpx;
  min-height: 72rpx;
  max-height: 240rpx;
  box-sizing: border-box;
}

.send-btn {
  background: #2563eb;
  color: #fff;
  border: none;
  border-radius: 16rpx;
  font-size: 28rpx;
  text-align: center;
  white-space: nowrap;
  flex-shrink: 0;
}

.send-btn[disabled] {
  background: #374151;
}
</style>
（内容由AI生成，仅供参考）
