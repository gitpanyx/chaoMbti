<!--
  SmsForm.vue - 手机号验证码表单（登录 / 绑定手机号共用）
  发送验证码 → 校验登录；若当前已是游客会话，后端会把手机号绑定到该账号。
-->
<template>
  <view class="sms-form">
    <view class="field">
      <input
        class="field-input"
        v-model="phone"
        type="number"
        maxlength="11"
        placeholder="请输入手机号"
        placeholder-class="field-ph"
      />
    </view>

    <view class="field code-field">
      <input
        class="field-input"
        v-model="code"
        type="number"
        maxlength="6"
        placeholder="6 位验证码"
        placeholder-class="field-ph"
      />
      <button class="code-btn" :disabled="counting || sending" @tap="onSendCode">
        {{ counting ? countdown + 's 后重发' : sending ? '发送中...' : '获取验证码' }}
      </button>
    </view>

    <button class="submit-btn" :disabled="submitting || !canSubmit" @tap="onSubmit">
      {{ submitting ? '处理中...' : submitText }}
    </button>

    <!-- 非生产环境后端会回显验证码，方便联调 -->
    <text v-if="debugCode" class="debug-tip">测试验证码：{{ debugCode }}</text>
  </view>
</template>

<script setup>
import { ref, computed, onUnmounted } from 'vue'
import { sendSmsCode, smsLogin } from '@/utils/auth.js'

// 仅声明 prop：submitText 由模板直接引用，无需在脚本里取用
defineProps({
  /** 提交按钮文案 */
  submitText: { type: String, default: '登录 / 绑定手机号' }
})
const emit = defineEmits(['success'])

const phone = ref('')
const code = ref('')
const sending = ref(false)
const submitting = ref(false)
const debugCode = ref('')

/** 重发倒计时（秒） */
const countdown = ref(0)
const counting = computed(() => countdown.value > 0)
let timer = null

const phoneValid = computed(() => /^1[3-9]\d{9}$/.test(phone.value.trim()))
const canSubmit = computed(() => phoneValid.value && code.value.trim().length === 6)

function startCountdown() {
  countdown.value = 60
  clearInterval(timer)
  timer = setInterval(() => {
    countdown.value -= 1
    if (countdown.value <= 0) {
      clearInterval(timer)
      timer = null
    }
  }, 1000)
}

async function onSendCode() {
  if (!phoneValid.value) {
    uni.showToast({ title: '手机号格式不正确', icon: 'none' })
    return
  }
  sending.value = true
  const res = await sendSmsCode(phone.value.trim())
  sending.value = false

  if (!res.success) {
    uni.showToast({ title: res.error, icon: 'none' })
    return
  }
  debugCode.value = res.debugCode || ''
  startCountdown()
  uni.showToast({ title: '验证码已发送', icon: 'none' })
}

async function onSubmit() {
  if (!canSubmit.value) {
    uni.showToast({ title: '请填写手机号与 6 位验证码', icon: 'none' })
    return
  }
  submitting.value = true
  const res = await smsLogin(phone.value.trim(), code.value.trim())
  submitting.value = false

  if (!res.success) {
    uni.showToast({ title: res.error, icon: 'none' })
    return
  }
  emit('success', res)
}

onUnmounted(() => {
  if (timer) clearInterval(timer)
})
</script>

<style lang="scss" scoped>
.sms-form {
  width: 100%;
  display: flex;
  flex-direction: column;
}

.field {
  display: flex;
  align-items: center;
  background: rgba(255, 255, 255, 0.85);
  border: 1rpx solid rgba(15, 23, 42, 0.08);
  border-radius: 20rpx;
  padding: 0 24rpx;
  margin-bottom: 20rpx;
}

.field-input {
  flex: 1;
  height: 88rpx;
  font-size: 30rpx;
  color: #1e293b;
}

.field-ph {
  color: #94a3b8;
}

.code-field {
  padding-right: 12rpx;
}

.code-btn {
  flex-shrink: 0;
  margin: 0;
  padding: 0 24rpx;
  height: 64rpx;
  line-height: 64rpx;
  font-size: 25rpx;
  color: #0f766e;
  background: rgba(45, 212, 191, 0.14);
  border: none;
  border-radius: 16rpx;

  &[disabled] {
    color: #94a3b8;
    background: rgba(148, 163, 184, 0.16);
  }
}

.submit-btn {
  margin-top: 8rpx;
  background: linear-gradient(135deg, #2dd4bf 0%, #0ea5e9 100%);
  color: #fff;
  border: none;
  border-radius: 999rpx;
  font-size: 32rpx;
  font-weight: 600;
  padding: 26rpx 0;
  width: 100%;
  box-shadow: 0 12rpx 28rpx rgba(14, 165, 233, 0.3);

  &[disabled] {
    opacity: 0.6;
  }
}

.debug-tip {
  margin-top: 16rpx;
  font-size: 24rpx;
  color: #f59e0b;
  text-align: center;
}
</style>
