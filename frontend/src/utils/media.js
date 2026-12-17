/**
 * media.js - 多模态媒体适配层（冒烟阶段：选图 / 录音 / 上传 / 识别）
 * - H5：uni.chooseImage 选图、MediaRecorder 录音、fetch + FormData 上传
 * - 小程序/App：chooseImage / getRecorderManager / uni.uploadFile（条件编译分叉）
 * 依赖后端 /api/v1/media/upload | /ocr | /asr（见 backend/controller/media.go）
 */
import { BASE_URL } from './request.js'

/** 读取登录 token（与 request.js 同源策略：Pinia 优先，回退 Storage） */
function authHeader() {
  let token = ''
  try {
    const { useAuthStore } = require('@/stores/auth.js')
    token = useAuthStore().token || ''
  } catch (e) {
    token = uni.getStorageSync('token') || ''
  }
  return token ? { Authorization: `Bearer ${token}` } : {}
}

/** 小程序/App 通用上传（multipart），返回后端 JSON */
function uniUpload(url, filePath, name = 'file') {
  return new Promise((resolve, reject) => {
    uni.uploadFile({
      url,
      filePath,
      name,
      header: { ...authHeader() },
      success: (res) => {
        try {
          resolve(JSON.parse(res.data))
        } catch (e) {
          reject(new Error('响应解析失败'))
        }
      },
      fail: (err) => reject(new Error((err && err.errMsg) || '上传失败'))
    })
  })
}

/** 统一 POST JSON，返回后端 JSON（{code,msg,data}） */
function postJson(path, data) {
  return new Promise((resolve, reject) => {
    uni.request({
      url: `${BASE_URL}${path}`,
      method: 'POST',
      data,
      header: { 'Content-Type': 'application/json', ...authHeader() },
      timeout: 60000,
      success: (res) => resolve(res.data),
      fail: (err) => reject(new Error((err && err.errMsg) || '请求失败'))
    })
  })
}

/** 选择一张图片，返回 { path, file? }（H5 下 file 为 File 对象，携带原始文件名） */
export function chooseImage() {
  return new Promise((resolve, reject) => {
    uni.chooseImage({
      count: 1,
      sizeType: ['compressed'],
      sourceType: ['album', 'camera'],
      success: (res) => {
        const path = res.tempFilePaths && res.tempFilePaths[0]
        const file = res.tempFiles && res.tempFiles[0] && res.tempFiles[0].file
        if (!path) {
          reject(new Error('未选择图片'))
          return
        }
        resolve({ path, file })
      },
      fail: () => reject(new Error('取消选择'))
    })
  })
}

/** 上传图片，返回后端 data（{url, kind, mime, size}） */
export async function uploadImage({ path, file }) {
  // #ifdef H5
  const fd = new FormData()
  const f = file || (await fetch(path).then((r) => r.blob()))
  const filename = (f && f.name) || 'upload.png'
  fd.append('file', f, filename)
  const res = await fetch(`${BASE_URL}/api/v1/media/upload?kind=image`, {
    method: 'POST',
    headers: { ...authHeader() },
    body: fd
  })
  return res.json()
  // #endif

  // #ifndef H5
  return uniUpload(`${BASE_URL}/api/v1/media/upload?kind=image`, path)
  // #endif
}

/** 图片取字：传后端返回的 url，得到 {code,msg,data:{text,provider}} */
export async function ocrByUrl(url) {
  return postJson('/api/v1/media/ocr', { url })
}

/** 语音转文字：H5 传 Blob，小程序传 { path }，返回 {code,msg,data} */
export async function asrUpload(src) {
  // #ifdef H5
  const fd = new FormData()
  fd.append('file', src, 'voice.wav')
  const res = await fetch(`${BASE_URL}/api/v1/media/asr`, {
    method: 'POST',
    headers: { ...authHeader() },
    body: fd
  })
  return res.json()
  // #endif

  // #ifndef H5
  return uniUpload(`${BASE_URL}/api/v1/media/asr`, src.path)
  // #endif
}

// #ifdef H5
/** 把 AudioBuffer 编码为单声道 16-bit PCM WAV Blob（DeepSeek /v1/tools/asr 要求该格式） */
function encodeWav(audioBuffer) {
  const samples = audioBuffer.getChannelData(0)
  const sampleRate = audioBuffer.sampleRate
  const len = samples.length
  const buffer = new ArrayBuffer(44 + len * 2)
  const view = new DataView(buffer)
  const writeStr = (offset, str) => {
    for (let i = 0; i < str.length; i++) view.setUint8(offset + i, str.charCodeAt(i))
  }
  writeStr(0, 'RIFF')
  view.setUint32(4, 36 + len * 2, true)
  writeStr(8, 'WAVE')
  writeStr(12, 'fmt ')
  view.setUint32(16, 16, true) // fmt 块长度
  view.setUint16(20, 1, true) // PCM
  view.setUint16(22, 1, true) // 单声道
  view.setUint32(24, sampleRate, true)
  view.setUint32(28, sampleRate * 2, true) // 字节率 = 采样率 × 声道 × 位深/8
  view.setUint16(32, 2, true) // 块对齐
  view.setUint16(34, 16, true) // 位深
  writeStr(36, 'data')
  view.setUint32(40, len * 2, true)
  let offset = 44
  for (let i = 0; i < len; i++) {
    const s = Math.max(-1, Math.min(1, samples[i]))
    view.setInt16(offset, s < 0 ? s * 0x8000 : s * 0x7fff, true)
    offset += 2
  }
  return new Blob([view], { type: 'audio/wav' })
}

/** 把录音 Blob（webm/opus 等）解码并重采样为 16kHz 单声道 WAV Blob */
async function blobToWav(blob) {
  const arrayBuffer = await blob.arrayBuffer()
  const Ctx = window.AudioContext || window.webkitAudioContext
  const ctx = new Ctx()
  let decoded
  try {
    decoded = await ctx.decodeAudioData(arrayBuffer)
  } finally {
    if (ctx.close) ctx.close()
  }
  const targetRate = 16000
  const offline = new OfflineAudioContext(
    1,
    Math.max(1, Math.ceil(decoded.duration * targetRate)),
    targetRate
  )
  const src = offline.createBufferSource()
  src.buffer = decoded
  src.connect(offline.destination)
  src.start()
  const rendered = await offline.startRendering()
  return encodeWav(rendered)
}

/** 静音判定阈值：16-bit PCM 采样峰值低于此值视为没采到声音（正常说话会在数千以上） */
const SILENCE_PEAK = 50

/** 读取 16-bit PCM WAV 的采样峰值（0~32768），用于判断是否录到了声音 */
async function wavPeak(blob) {
  const b = new Uint8Array(await blob.arrayBuffer())
  let peak = 0
  for (let i = 44; i + 1 < b.length; i += 2) {
    const v = (b[i + 1] << 8) | b[i]
    const s = v & 0x8000 ? v - 0x10000 : v
    const a = s < 0 ? -s : s
    if (a > peak) peak = a
  }
  return peak
}
// #endif

/**
 * 创建录音器，返回 { start, stop }
 * - H5：MediaRecorder（产出 WAV Blob，已转 16-bit PCM 以适配 DeepSeek ASR）
 * - 小程序/App：getRecorderManager（产出临时文件路径）
 */
export function createRecorder() {
  // #ifdef H5
  let stream = null
  let mr = null
  let chunks = []
  return {
    start: async () => {
      stream = await navigator.mediaDevices.getUserMedia({ audio: true })
      chunks = []
      mr = new MediaRecorder(stream)
      mr.ondataavailable = (e) => {
        if (e.data && e.data.size) chunks.push(e.data)
      }
      mr.start()
    },
    stop: () =>
      new Promise((resolve, reject) => {
        mr.onstop = async () => {
          try {
            stream.getTracks().forEach((t) => t.stop())
          } catch (e) {
            /* 忽略停止音轨失败 */
          }
          let wav
          try {
            const blob = new Blob(chunks, { type: (mr && mr.mimeType) || 'audio/webm' })
            wav = await blobToWav(blob)
          } catch (e) {
            reject(new Error('录音格式转换失败'))
            return
          }
          // 麦克风常被静音 / 选错输入设备 → 采到整段静音，提前拦截并给出明确提示
          if ((await wavPeak(wav)) < SILENCE_PEAK) {
            reject(new Error('没听到声音：请检查麦克风设备是否被静音或选错，再重试'))
            return
          }
          resolve(wav)
        }
        mr.stop()
      })
  }
  // #endif

  // #ifndef H5
  let rm = null
  return {
    start: () =>
      new Promise((resolve, reject) => {
        rm = uni.getRecorderManager()
        rm.onStart(() => resolve())
        rm.onError((err) => reject(new Error((err && err.errMsg) || '录音失败')))
        rm.start({ format: 'mp3', duration: 60000 })
      }),
    stop: () =>
      new Promise((resolve) => {
        rm.onStop((res) => resolve({ path: res.tempFilePath }))
        rm.stop()
      })
  }
  // #endif
}

export default { chooseImage, uploadImage, ocrByUrl, asrUpload, createRecorder }
