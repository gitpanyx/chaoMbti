<!--
  teashop.vue - 阿茶叔茶铺（多主题 AI 对话）
  主题：摆茶话 / 讲古 / 教潮汕话 / 评工夫茶
-->
<template>
  <view class="teashop">
    <!-- 背景光斑 -->
    <view class="blob blob-a"></view>
    <view class="blob blob-b"></view>

    <!-- 老板信息 -->
    <view class="shop-head">
      <view class="shop-avatar">🫖</view>
      <view class="shop-info">
        <text class="shop-name">阿茶叔的茶铺</text>
        <text class="shop-desc">茶薄人情厚 · 坐下食杯茶</text>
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
    <scroll-view class="chat-body" scroll-y :scroll-into-view="'msg-' + (messages.length - 1)" :scroll-with-animation="true">
      <view class="chat-list">
        <view v-for="(msg, idx) in messages" :key="idx" :id="'msg-' + idx" class="chat-msg" :class="msg.role">
          <text v-if="msg.role === 'assistant'" class="msg-avatar">🫖</text>
          <view class="msg-content">{{ msg.content }}</view>
        </view>
        <view v-if="loading" class="chat-msg assistant">
          <text class="msg-avatar">🫖</text>
          <view class="msg-content typing">阿茶叔正在泡茶思考中...</view>
        </view>
        <view class="chat-bottom-space"></view>
      </view>
    </scroll-view>

    <!-- 输入区 -->
    <view class="chat-input-row">
      <input
        class="chat-input"
        v-model="input"
        :placeholder="placeholder"
        confirm-type="send"
        @confirm="send"
      />
      <button class="chat-send-btn" @tap="send" :disabled="!input.trim() || loading">发送</button>
    </view>
  </view>
</template>

<script setup>
import { ref, computed } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { request } from '@/utils/request.js'
import { fetchQuota, setQuotaDegrade } from '@/utils/quota.js'

// 话题兜底数据
const fallbackTopics = [
  { key: 'chat', name: '摆茶话', desc: '和茶铺老板聊心事、唠家常' },
  { key: 'history', name: '讲古', desc: '听阿茶叔讲潮汕典故与趣闻' },
  { key: 'dialect', name: '教潮汕话', desc: '跟阿茶叔学几句地道潮汕话' },
  { key: 'tea', name: '评工夫茶', desc: '聊聊工夫茶的门道与讲究' }
]
const topics = ref(fallbackTopics)
const currentTopic = ref('chat')

// 每个话题独立的消息历史
const histories = ref({})
const messages = computed(() => histories.value[currentTopic.value] || [])

const input = ref('')
const loading = ref(false)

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

const placeholderMap = {
  chat: '跟阿茶叔摆摆茶话...',
  history: '想听哪段潮汕故事？',
  dialect: '想学哪句潮汕话？',
  tea: '聊聊工夫茶的门道...'
}
const placeholder = computed(() => placeholderMap[currentTopic.value] || '跟阿茶叔聊聊...')

const greetingMap = {
  chat: '来，坐。食杯茶先。今日有咩心事欲共阿叔讲？（有什么心事想跟阿叔说？）',
  history: '想听古？阿叔这肚子里的潮汕故事，三日三夜讲不完。你想听红头船下南洋，还是牌坊街的旧事？',
  dialect: '想学潮汕话？阿叔教你。你想学哪方面的——打招呼、食饭，还是做生意用的？',
  tea: '来评茶。你平时食乜茶？（你平时喝什么茶？）凤凰单丛、蜜兰香，还是鸭屎香？'
}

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
    histories.value[key].push({ role: 'assistant', content: greetingMap[key] || greetingMap.chat })
  }
}

const send = async () => {
  const text = input.value.trim()
  if (!text || loading.value) return

  const topic = currentTopic.value
  const list = histories.value[topic] || (histories.value[topic] = [])
  input.value = ''
  list.push({ role: 'user', content: text })
  loading.value = true

  const msgs = list
    .filter(m => m.role === 'user' || m.role === 'assistant')
    .map(m => ({ role: m.role, content: m.content }))

  const res = await request('/api/v1/personality/chat', 'POST', {
    topic,
    messages: msgs,
    stream: false
  })

  loading.value = false

  if (res.ok && res.data && res.data.choices && res.data.choices.length > 0) {
    list.push({ role: 'assistant', content: res.data.choices[0].message.content })
  } else if (res.data && res.data.msg) {
    // 额度耗尽 / 限流等后端错误提示
    list.push({ role: 'assistant', content: res.data.msg })
  } else {
    list.push({ role: 'assistant', content: '后生仔，茶铺今日信号唔好，你等一下再来讲～（网络出了点问题，稍后再试）' })
  }

  refreshQuota()
}

onLoad(() => {
  loadTopics()
  pushGreeting('chat')
  refreshQuota()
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
</style>
