<!--
  teashop.vue - 活头仔的小馆（多主题 AI 对话）
  IP 文案统一来自 backend/config/ip.config.json（见 @/utils/ip.js）
-->
<template>
  <view class="teashop">
    <!-- 背景光斑 -->
    <view class="blob blob-a"></view>
    <view class="blob blob-b"></view>

    <!-- 老板信息 -->
    <view class="shop-head">
      <image class="shop-avatar" src="/static/avatar/huotouzai.jpg" mode="aspectFill" />
      <view class="shop-info">
        <text class="shop-name">{{ persona.shopName }}</text>
        <text class="shop-desc">{{ persona.slogan }}</text>
      </view>
    </view>

    <!-- 今日剩余额度 + 手动省流 -->
    <view v-if="quota" class="quota-bar">
      <view class="quota-main">
        <view class="quota-track">
          <view class="quota-fill" :class="{ warn: quota.degraded }" :style="{ width: quota.percent + '%' }"></view>
        </view>
        <text class="quota-text">{{ quotaText }}</text>
      </view>
      <view class="degrade-btn" :class="{ on: quota.manual }" @tap="toggleDegrade">
        {{ quota.manual ? '省流中' : '省流模式' }}
      </view>
    </view>

    <!-- 话题切换 -->
    <scroll-view class="topic-bar" scroll-x show-scrollbar="false">
      <view class="topic-row">
        <view
          v-for="t in topics"
          :key="t.key"
          class="topic-chip"
          :class="{ active: t.key === currentTopic }"
          @tap="switchTopic(t.key)"
        >
          {{ t.name }}
        </view>
      </view>
    </scroll-view>

    <!-- 对话区 -->
    <scroll-view class="chat-body" scroll-y :scroll-into-view="scrollAnchor" :scroll-with-animation="true">
      <view class="chat-list">
        <view v-for="(msg, idx) in messages" :key="idx" :id="'msg-' + idx" class="chat-msg" :class="msg.role">
          <image v-if="msg.role === 'assistant'" class="msg-avatar" src="/static/avatar/huotouzai.jpg" mode="aspectFill" />
          <view class="msg-content">{{ msg.content }}</view>
        </view>
        <!-- 流式输出气泡：逐字渲染中 -->
        <view v-if="streaming && streamTopic === currentTopic" class="chat-msg assistant">
          <image class="msg-avatar" src="/static/avatar/huotouzai.jpg" mode="aspectFill" />
          <view v-if="streamText" class="msg-content">{{ streamText }}</view>
          <view v-else class="msg-content typing">{{ persona.typingText }}</view>
        </view>
        <view id="chat-bottom-anchor" class="chat-bottom-space"></view>
      </view>
    </scroll-view>

    <!-- 多模态工具条（冒烟阶段：图片取字 / 语音输入） -->
    <view class="chat-toolbar">
      <view class="tool-btn" :class="{ busy: mediaBusy || loading }" @tap="onPickImage">📷 取字</view>
      <view class="tool-btn" :class="{ rec: recording }" @tap="onToggleRecord">
        {{ recording ? '⏺ 停止' : '🎤 语音' }}
      </view>
    </view>

    <!-- 输入区 -->
    <view class="chat-input-row">
      <input
        class="chat-input"
        v-model="input"
        :placeholder="placeholder"
        confirm-type="send"
        @confirm="send"
      />
      <button v-if="loading" class="chat-send-btn stop-btn" @tap="stop">停止</button>
      <button v-else class="chat-send-btn" @tap="send" :disabled="!input.trim()">发送</button>
    </view>

    <!-- 识别结果确认（可编辑）：确认后直接作为用户消息发给大模型思考 -->
    <view v-if="confirmShow" class="confirm-mask">
      <view class="confirm-card">
        <text class="confirm-title">{{ confirmTitle }}</text>
        <text class="confirm-tip">请确认识别内容是否正确，可直接修改：</text>
        <textarea
          class="confirm-textarea"
          v-model="confirmText"
          :maxlength="300"
          placeholder="识别内容为空，可在此输入"
        />
        <view class="confirm-actions">
          <view class="confirm-btn ghost" @tap="cancelConfirm">重来</view>
          <view class="confirm-btn primary" @tap="acceptConfirm">正确，发送</view>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup>
import { ref, computed, nextTick } from 'vue'
import { onLoad, onUnload } from '@dcloudio/uni-app'
import { request, BASE_URL } from '@/utils/request.js'
import { fetchQuota, setQuotaDegrade } from '@/utils/quota.js'
import { streamChat } from '@/utils/streamChat.js'
import { persona, topics as ipTopics, topicByKey } from '@/utils/ip.js'
import { chooseImage, uploadImage, ocrByUrl, asrUpload, createRecorder } from '@/utils/media.js'

// 小馆聊天地址（流式走 NDJSON，见 utils/streamChat.js）
const CHAT_URL = BASE_URL + '/api/v1/personality/chat'

// 话题兜底数据（来自 IP 配置源）
const fallbackTopics = ipTopics.map(t => ({ key: t.key, name: t.name, desc: t.desc }))
const topics = ref(fallbackTopics)
const currentTopic = ref('chat')

// 每个话题独立的消息历史
const histories = ref({})
const messages = computed(() => histories.value[currentTopic.value] || [])

const input = ref('')
const loading = ref(false)

// 流式输出状态
const streaming = ref(false)    // 是否正在流式输出（控制流式气泡显隐）
const streamText = ref('')      // 流式气泡当前文本（逐字增长）
const streamTopic = ref('')     // 流式所属话题：切换话题时避免误显示
let streamBuffer = ''           // 累积原始文本，结束时固化为正式消息
let streamTask = null           // 当前流式任务 { abort, promise }

// 滚动锚点：值变化即触发 scroll-view 滚到底部（跟随流式增长）
const scrollAnchor = ref('')
const scrollToBottom = () => {
  scrollAnchor.value = ''
  nextTick(() => {
    scrollAnchor.value = 'chat-bottom-anchor'
  })
}

// 今日剩余额度
const quota = ref(null)
const quotaText = computed(() => {
  if (!quota.value) return ''
  return `今日剩余额度 ¥${quota.value.remaining.toFixed(2)} / ¥${quota.value.budget.toFixed(2)}`
})

async function refreshQuota() {
  quota.value = await fetchQuota()
}

// 手动切换省流（降级）模式：开启后用更便宜的模型 + 更短输出，省额度
async function toggleDegrade() {
  if (!quota.value) return
  const next = !quota.value.manual
  const ok = await setQuotaDegrade(next)
  if (ok) {
    quota.value = { ...quota.value, manual: next }
    uni.showToast({ title: next ? '已开启省流模式' : '已关闭省流模式', icon: 'none' })
  } else {
    uni.showToast({ title: '设置失败，请重试', icon: 'none' })
  }
}

// 输入框占位与首次招呼语（均来自 IP 配置源）
const placeholder = computed(() => topicByKey(currentTopic.value).placeholder)

const loadTopics = async () => {
  const res = await request('/api/v1/personality/topics', 'GET')
  if (res.ok && res.data && res.data.code === 0 && res.data.data.list) {
    topics.value = res.data.data.list
  }
}

const switchTopic = (key) => {
  currentTopic.value = key
  if (!histories.value[key]) {
    histories.value[key] = []
    pushGreeting(key)
  }
}

const pushGreeting = (key) => {
  histories.value[key] = histories.value[key] || []
  if (histories.value[key].length === 0) {
    histories.value[key].push({ role: 'assistant', content: topicByKey(key).greeting })
  }
}

// 追加一条助手消息（并滚动到底部）
const pushAssistant = (topic, content) => {
  const list = histories.value[topic] || (histories.value[topic] = [])
  list.push({ role: 'assistant', content })
  scrollToBottom()
}

// 把流式缓冲固化为一条正式消息（正常结束 / 用户中断时调用，保留已生成内容）
const commitStream = (topic) => {
  if (streamBuffer) pushAssistant(topic, streamBuffer)
  streamBuffer = ''
  streamText.value = ''
}

// 错误文案：后端业务提示（中文，如额度耗尽）原样展示；网络层错误给 IP 兜底话术
const errorText = (err) => {
  const msg = (err && err.message) || ''
  return /[\u4e00-\u9fa5]/.test(msg)
    ? msg
    : '后生仔，今日信号唔好，你等一下再来讲～（网络出了点问题，稍后再试）'
}

// 发送一条用户消息并流式接收回复（source 为空表示手动输入，否则为图片/语音识别来源）
const doSend = async (text, source = '') => {
  if (!text || loading.value) return

  const topic = currentTopic.value
  const list = histories.value[topic] || (histories.value[topic] = [])
  list.push({ role: 'user', content: text })

  loading.value = true
  streaming.value = true
  streamTopic.value = topic
  streamBuffer = ''
  streamText.value = ''
  scrollToBottom()

  const msgs = list.map(m => ({ role: m.role, content: m.content }))
  const body = { topic, messages: msgs, stream: true }
  if (source) body.source = source

  let cachedReply = false // 本次回复是否命中服务端缓存（来自同图/同文的复用，未消耗 token）
  try {
    streamTask = streamChat({
      url: CHAT_URL,
      body,
      onDelta: (t) => {
        streamBuffer += t
        streamText.value = streamBuffer
        scrollToBottom()
      },
      onDone: (cached) => {
        cachedReply = cached
      }
    })
    await streamTask.promise
    commitStream(topic)
    if (cachedReply) uni.showToast({ title: '⚡ 命中缓存，未消耗额度', icon: 'none' })
  } catch (err) {
    commitStream(topic)
    pushAssistant(topic, errorText(err))
  } finally {
    loading.value = false
    streaming.value = false
    streamTask = null
    refreshQuota()
  }
}

// 手动发送输入框内容（清空输入框后提交）
const send = () => {
  const text = input.value.trim()
  if (!text || loading.value) return
  input.value = ''
  doSend(text)
}

// 用户点「停止」：中断请求，保留已生成内容
const stop = () => {
  if (streamTask && streamTask.abort) streamTask.abort()
}

// ===== 多模态：图片取字 / 语音输入 =====
const mediaBusy = ref(false) // 取字/转写处理中
const recording = ref(false) // 是否正在录音
let recorder = null          // 录音器实例

// 识别结果确认弹窗（可编辑）：确认返回文本，取消/重来返回空串
const confirmShow = ref(false)
const confirmText = ref('')
const confirmSource = ref('')
const confirmTitle = computed(() => (confirmSource.value === 'image' ? '确认图片识别内容' : '确认语音转写内容'))
let confirmResolver = null

const askConfirm = (text, source) => {
  confirmText.value = text
  confirmSource.value = source
  confirmShow.value = true
  return new Promise((resolve) => {
    confirmResolver = resolve
  })
}

const acceptConfirm = () => {
  const text = confirmText.value.trim()
  confirmShow.value = false
  if (confirmResolver) confirmResolver(text)
  confirmResolver = null
}

const cancelConfirm = () => {
  confirmShow.value = false
  if (confirmResolver) confirmResolver('')
  confirmResolver = null
}

// 图片取字：选图 → 上传 → OCR → 用户确认 → 提交大模型思考（source=image）
const onPickImage = async () => {
  if (mediaBusy.value || loading.value) return
  try {
    const picked = await chooseImage()
    mediaBusy.value = true
    uni.showLoading({ title: '识别中...' })
    const up = await uploadImage(picked)
    if (!up || up.code !== 0) throw new Error((up && up.msg) || '上传失败')
    const r = await ocrByUrl(up.data.url)
    if (!r || r.code !== 0) throw new Error((r && r.msg) || '识别失败')
    const text = ((r.data && r.data.text) || '').trim()
    uni.hideLoading()
    if (!text) {
      uni.showToast({ title: '这张图没识别到文字', icon: 'none' })
      return
    }
    const confirmed = await askConfirm(text, 'image')
    if (confirmed) await doSend(confirmed, 'image')
  } catch (err) {
    const msg = (err && err.message) || '取字失败'
    if (msg !== '取消选择') uni.showToast({ title: msg, icon: 'none' })
  } finally {
    uni.hideLoading()
    mediaBusy.value = false
  }
}

// 语音输入：点一下开始录音，再点一下停止转写 → 用户确认 → 提交大模型思考（source=voice）
const onToggleRecord = async () => {
  if (mediaBusy.value) return
  if (!recording.value) {
    try {
      recorder = createRecorder()
      await recorder.start()
      recording.value = true
    } catch (err) {
      uni.showToast({ title: '麦克风不可用', icon: 'none' })
    }
    return
  }
  recording.value = false
  try {
    mediaBusy.value = true
    uni.showLoading({ title: '转写中...' })
    const src = await recorder.stop()
    const r = await asrUpload(src)
    if (!r || r.code !== 0) throw new Error((r && r.msg) || '转写失败')
    const text = ((r.data && r.data.text) || '').trim()
    uni.hideLoading()
    if (!text) {
      uni.showToast({ title: '没听清内容，请靠近麦克风再说一次', icon: 'none' })
      return
    }
    const confirmed = await askConfirm(text, 'voice')
    if (confirmed) await doSend(confirmed, 'voice')
  } catch (err) {
    uni.showToast({ title: (err && err.message) || '转写失败', icon: 'none' })
  } finally {
    uni.hideLoading()
    mediaBusy.value = false
    recorder = null
  }
}

onLoad(() => {
  loadTopics()
  pushGreeting('chat')
  refreshQuota()
})

onUnload(() => {
  // 离开页面时中断未完成的流式请求，避免额度继续消耗
  if (streamTask && streamTask.abort) streamTask.abort()
  streamTask = null
  // 释放录音资源（若仍在录音）
  if (recording.value && recorder) {
    try {
      recorder.stop()
    } catch (e) {
      /* 忽略停止失败 */
    }
    recorder = null
  }
})
</script>

<style lang="scss" scoped>
.teashop {
  position: relative;
  display: flex;
  flex-direction: column;
  height: 100vh;
  overflow: hidden;
  background: linear-gradient(170deg, #eef4f8 0%, #f6f7fb 45%, #fdf1f5 100%);
}

.blob {
  position: absolute;
  border-radius: 50%;
  filter: blur(70rpx);
  opacity: 0.5;
  z-index: 0;
  pointer-events: none;
}
.blob-a { width: 380rpx; height: 380rpx; top: -140rpx; right: -120rpx; background: #99f6e4; }
.blob-b { width: 340rpx; height: 340rpx; bottom: 120rpx; left: -140rpx; background: #bae6fd; }

/* 老板信息（玻璃头） */
.shop-head {
  position: relative;
  z-index: 1;
  display: flex;
  align-items: center;
  padding: 28rpx 32rpx;
  flex-shrink: 0;
  background: rgba(255, 255, 255, 0.62);
  backdrop-filter: blur(20px);
  border-bottom: 1rpx solid rgba(15, 23, 42, 0.05);
}

.shop-avatar {
  width: 84rpx;
  height: 84rpx;
  border-radius: 24rpx;
  background: linear-gradient(135deg, rgba(45, 212, 191, 0.22), rgba(14, 165, 233, 0.18));
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 44rpx;
  margin-right: 20rpx;
  flex-shrink: 0;
}

.shop-info {
  display: flex;
  flex-direction: column;
}

.shop-name {
  font-size: 32rpx;
  font-weight: 700;
  color: #0f172a;
}

.shop-desc {
  font-size: 22rpx;
  color: #94a3b8;
  margin-top: 6rpx;
}

/* 今日剩余额度 + 手动省流 */
.quota-bar {
  position: relative;
  z-index: 1;
  display: flex;
  align-items: center;
  padding: 14rpx 32rpx;
  background: rgba(255, 255, 255, 0.45);
  border-bottom: 1rpx solid rgba(15, 23, 42, 0.04);
  flex-shrink: 0;
}

.quota-main {
  flex: 1;
  min-width: 0;
  margin-right: 20rpx;
}

.quota-track {
  height: 8rpx;
  border-radius: 999rpx;
  background: rgba(15, 23, 42, 0.08);
  overflow: hidden;
}

.quota-fill {
  height: 100%;
  width: 0;
  border-radius: 999rpx;
  background: linear-gradient(90deg, #2dd4bf, #0ea5e9);
  transition: width 0.3s;
}

.quota-fill.warn {
  background: linear-gradient(90deg, #fbbf24, #f59e0b);
}

.quota-text {
  display: block;
  margin-top: 8rpx;
  font-size: 22rpx;
  color: #94a3b8;
}

/* 手动省流开关 */
.degrade-btn {
  flex-shrink: 0;
  font-size: 22rpx;
  padding: 10rpx 24rpx;
  border-radius: 999rpx;
  color: #64748b;
  background: rgba(15, 23, 42, 0.06);
  border: 1rpx solid rgba(15, 23, 42, 0.06);
  transition: all 0.2s;

  &.on {
    color: #fff;
    background: linear-gradient(135deg, #2dd4bf, #0ea5e9);
    border-color: transparent;
    box-shadow: 0 8rpx 20rpx rgba(14, 165, 233, 0.24);
  }
}

/* 话题栏 */
.topic-bar {
  position: relative;
  z-index: 1;
  white-space: nowrap;
  flex-shrink: 0;
}

.topic-row {
  display: inline-flex;
  gap: 16rpx;
  padding: 20rpx 32rpx;
}

.topic-chip {
  display: inline-block;
  padding: 12rpx 32rpx;
  border-radius: 999rpx;
  font-size: 26rpx;
  color: #475569;
  background: rgba(255, 255, 255, 0.7);
  border: 1rpx solid rgba(255, 255, 255, 0.8);
  transition: all 0.3s;

  &.active {
    background: linear-gradient(135deg, #2dd4bf, #0ea5e9);
    color: #fff;
    font-weight: 600;
    border-color: transparent;
    box-shadow: 0 8rpx 20rpx rgba(14, 165, 233, 0.24);
  }
}

/* 对话区：padding 放在内层容器（scroll-view 上的 padding 在真机会被忽略导致内容贴边溢出） */
.chat-body {
  position: relative;
  z-index: 1;
  flex: 1;
  width: 100%;
  box-sizing: border-box;
  overflow-y: auto;
}

.chat-list {
  box-sizing: border-box;
  padding: 24rpx 32rpx 0;
}

.chat-msg {
  display: flex;
  align-items: flex-start;
  margin-bottom: 28rpx;

  &.user {
    justify-content: flex-end;

    .msg-content {
      background: linear-gradient(135deg, #2dd4bf, #0ea5e9);
      color: #fff;
      max-width: 76%;
      padding: 20rpx 28rpx;
      border-radius: 28rpx 6rpx 28rpx 28rpx;
      font-size: 28rpx;
      line-height: 1.65;
      box-shadow: 0 8rpx 24rpx rgba(14, 165, 233, 0.2);
    }
  }

  &.assistant {
    justify-content: flex-start;

    .msg-content {
      background: rgba(255, 255, 255, 0.8);
      backdrop-filter: blur(20px);
      color: #1e293b;
      max-width: 78%;
      padding: 20rpx 28rpx;
      border-radius: 6rpx 28rpx 28rpx 28rpx;
      font-size: 28rpx;
      line-height: 1.65;
      border: 1rpx solid rgba(255, 255, 255, 0.85);
      box-shadow: 0 6rpx 20rpx rgba(15, 23, 42, 0.05);
    }
  }
}

/* 气泡内容：统一 box-sizing，长文本/长英文强制换行，避免右侧溢出 */
.msg-content {
  box-sizing: border-box;
  word-break: break-word;
  overflow-wrap: anywhere;
}

.msg-avatar {
  width: 56rpx;
  height: 56rpx;
  border-radius: 18rpx;
  background: rgba(255, 255, 255, 0.7);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 32rpx;
  margin-right: 16rpx;
  flex-shrink: 0;
}

.msg-content.typing {
  color: #0ea5a4;
  font-style: italic;
  font-size: 26rpx;
}

.chat-bottom-space {
  height: 24rpx;
}

/* 输入区 */
.chat-input-row {
  position: relative;
  z-index: 1;
  display: flex;
  align-items: center;
  padding: 16rpx 24rpx;
  padding-bottom: calc(16rpx + env(safe-area-inset-bottom));
  background: rgba(255, 255, 255, 0.72);
  backdrop-filter: blur(20px);
  border-top: 1rpx solid rgba(15, 23, 42, 0.05);
  flex-shrink: 0;
}

.chat-input {
  flex: 1;
  height: 76rpx;
  background: rgba(15, 23, 42, 0.05);
  border-radius: 999rpx;
  padding: 0 32rpx;
  font-size: 28rpx;
  color: #0f172a;
  margin-right: 16rpx;
}

.chat-send-btn {
  width: 128rpx;
  height: 76rpx;
  background: linear-gradient(135deg, #2dd4bf, #0ea5e9);
  color: #fff;
  border-radius: 999rpx;
  font-size: 28rpx;
  font-weight: 600;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 0;
  border: none;
  line-height: 76rpx;
  box-shadow: 0 8rpx 20rpx rgba(14, 165, 233, 0.24);

  &::after { border: none; }

  &[disabled] {
    opacity: 0.4;
    box-shadow: none;
  }
}

/* 停止按钮：流式输出中替换「发送」，用暗红区分可中断态 */
.stop-btn {
  background: linear-gradient(135deg, #f87171, #ef4444);
  box-shadow: 0 8rpx 20rpx rgba(239, 68, 68, 0.24);
}

/* 多模态工具条（冒烟阶段） */
.chat-toolbar {
  position: relative;
  z-index: 1;
  display: flex;
  gap: 16rpx;
  padding: 12rpx 24rpx;
  background: rgba(255, 255, 255, 0.62);
  backdrop-filter: blur(20px);
  border-top: 1rpx solid rgba(15, 23, 42, 0.04);
  flex-shrink: 0;
}

.tool-btn {
  font-size: 24rpx;
  color: #475569;
  padding: 10rpx 26rpx;
  border-radius: 999rpx;
  background: rgba(255, 255, 255, 0.85);
  border: 1rpx solid rgba(15, 23, 42, 0.06);
  transition: all 0.2s;

  &.busy {
    opacity: 0.5;
  }

  &.rec {
    color: #fff;
    background: linear-gradient(135deg, #f87171, #ef4444);
    border-color: transparent;
    box-shadow: 0 8rpx 20rpx rgba(239, 68, 68, 0.24);
  }
}

/* 识别结果确认弹窗（可编辑） */
.confirm-mask {
  position: fixed;
  left: 0;
  top: 0;
  right: 0;
  bottom: 0;
  z-index: 99;
  background: rgba(15, 23, 42, 0.45);
  backdrop-filter: blur(4px);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 0 48rpx;
}

.confirm-card {
  width: 100%;
  box-sizing: border-box;
  background: #fff;
  border-radius: 28rpx;
  padding: 36rpx 32rpx;
  box-shadow: 0 24rpx 60rpx rgba(15, 23, 42, 0.2);
}

.confirm-title {
  display: block;
  font-size: 32rpx;
  font-weight: 700;
  color: #0f172a;
}

.confirm-tip {
  display: block;
  margin-top: 12rpx;
  font-size: 24rpx;
  color: #94a3b8;
}

.confirm-textarea {
  width: 100%;
  box-sizing: border-box;
  margin-top: 20rpx;
  height: 220rpx;
  padding: 20rpx 24rpx;
  font-size: 28rpx;
  color: #0f172a;
  line-height: 1.6;
  background: rgba(15, 23, 42, 0.05);
  border-radius: 16rpx;
}

.confirm-actions {
  display: flex;
  gap: 20rpx;
  margin-top: 28rpx;
}

.confirm-btn {
  flex: 1;
  height: 80rpx;
  border-radius: 999rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 28rpx;
  font-weight: 600;

  &.ghost {
    color: #64748b;
    background: rgba(15, 23, 42, 0.06);
  }

  &.primary {
    color: #fff;
    background: linear-gradient(135deg, #2dd4bf, #0ea5e9);
    box-shadow: 0 8rpx 20rpx rgba(14, 165, 233, 0.24);
  }
}
</style>
