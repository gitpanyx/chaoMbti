/**
 * streamChat.js - 统一的「NDJSON 流式」客户端
 *
 * 后端 /api/v1/chat 在 stream=true 时返回的是一条「每行一个 JSON 对象」的流：
 *   {"r":"思考增量"} / {"c":"正文增量"} / {"done":true} / {"err":"..."}
 *
 * 各端读取增量的能力不同，这里做统一收口：
 *   - H5    ：fetch + ReadableStream（浏览器原生可增量读取，可用 AbortController 中断）
 *   - 小程序 ：uni.request({ enableChunked: true }) + onChunkReceived
 *
 * 两个必须保证的正确性点（缺失会导致「随机丢字」）：
 *   1) UTF-8 多字节安全：解码用 TextDecoder.decode(value, { stream: true })（同一个 decoder 实例）
 *   2) 跨包缓冲：按 '\n' 分帧，行不完整时留在缓冲区，等下一个分片拼上再解析
 *
 * 对外语义：
 *   - 拿到 {done} 或流自然结束 → promise resolve
 *   - 网络错误 / {err} / {code,msg} 业务错误 → promise reject
 *   - 调 abort() 主动停止 → 视为正常结束（resolve），已生成内容由调用方保留
 */

const JSON_HEADER = { 'Content-Type': 'application/json' }

/** 读取 C 端 token（与 request.js 保持一致：优先 store，回退 Storage） */
function readToken() {
  try {
    const { useAuthStore } = require('@/stores/auth.js')
    return useAuthStore().token || ''
  } catch (e) {
    return uni.getStorageSync('token') || ''
  }
}

/**
 * 按行切分 NDJSON 的解析器。
 * 只在拿到「完整一行」时才解析，避免把跨分片的半个 JSON 直接丢掉。
 */
function createLineParser(onObject) {
  let buffer = ''
  function consume(line) {
    const trimmed = line.trim()
    if (!trimmed) return
    try {
      onObject(JSON.parse(trimmed))
    } catch (e) {
      // 非 JSON 行（心跳 / 空行）忽略
    }
  }
  return {
    /** 喂入一段新文本 */
    push(text) {
      if (!text) return
      buffer += text
      let idx
      while ((idx = buffer.indexOf('\n')) >= 0) {
        consume(buffer.slice(0, idx))
        buffer = buffer.slice(idx + 1)
      }
    },
    /** 流结束时冲掉缓冲区残片（后端每块都带结尾换行，这里是兜底） */
    end() {
      consume(buffer)
      buffer = ''
    }
  }
}

/** 把解析出的对象分发到业务回调（两端共用同一套语义） */
function createDispatcher(handlers) {
  return function dispatch(obj) {
    if (!obj || typeof obj !== 'object') return
    if (obj.r && handlers.onReasoning) handlers.onReasoning(obj.r)
    if (obj.c && handlers.onDelta) handlers.onDelta(obj.c)
    if (obj.done) {
      if (handlers.onDone) handlers.onDone(!!obj.cached)
      return
    }
    if (obj.err) {
      if (handlers.onError) handlers.onError(new Error(obj.err))
      return
    }
    // 额度耗尽 / 限流等错误以普通 JSON 返回（含 code/msg）
    if (obj.code || obj.msg || obj.error) {
      if (handlers.onError) handlers.onError(new Error(obj.msg || obj.error || `HTTP ${obj.code}`))
    }
  }
}

// #ifdef H5
/** H5：fetch + ReadableStream，支持 AbortController 中断 */
function streamViaFetch({ url, body, handlers, isFinished, onEnd, onFail }) {
  const controller = new AbortController()

  const run = (async () => {
    const header = { ...JSON_HEADER }
    const token = readToken()
    if (token) header.Authorization = `Bearer ${token}`

    const res = await fetch(url, {
      method: 'POST',
      headers: header,
      body: JSON.stringify(body),
      signal: controller.signal
    })

    if (!res.ok) {
      let msg = `HTTP ${res.status}`
      try {
        const j = await res.json()
        msg = j.msg || j.error || msg
      } catch (e) {
        // 响应体不是 JSON，沿用状态码
      }
      onFail(new Error(msg))
      return
    }

    if (!res.body || !res.body.getReader) {
      onFail(new Error('当前浏览器不支持流式响应'))
      return
    }

    const parser = createLineParser(createDispatcher(handlers))
    const decoder = new TextDecoder('utf-8')
    const reader = res.body.getReader()

    try {
      for (;;) {
        const { done, value } = await reader.read()
        if (done) break
        // stream:true —— 保证跨分片的 UTF-8 多字节字符不会被截断
        parser.push(decoder.decode(value, { stream: true }))
        // 已收到 done / 出错时主动停止读取
        if (isFinished()) break
      }
      if (!isFinished()) {
        parser.push(decoder.decode())
        parser.end()
        onEnd()
      }
    } finally {
      try {
        reader.releaseLock()
      } catch (e) {
        // 忽略
      }
    }
  })()

  // 中断/异常不产生未处理的 Promise rejection
  run.catch((err) => {
    if (err && err.name === 'AbortError') return
    onFail(err instanceof Error ? err : new Error('请求失败'))
  })

  return { abort: () => controller.abort() }
}
// #endif

// #ifndef H5
/** 小程序：uni.request + enableChunked */
function streamViaUniRequest({ url, body, handlers, onEnd, onFail }) {
  const header = { ...JSON_HEADER }
  const token = readToken()
  if (token) header.Authorization = `Bearer ${token}`

  const decoder = new TextDecoder('utf-8')
  const parser = createLineParser(createDispatcher(handlers))

  const task = uni.request({
    url,
    method: 'POST',
    enableChunked: true,
    header,
    data: body,
    success: (res) => {
      // 非 2xx（如额度耗尽 429）不会走 fail，需要在这里识别
      if (res && res.statusCode >= 400) {
        let msg = `HTTP ${res.statusCode}`
        try {
          const j = typeof res.data === 'string' ? JSON.parse(res.data) : res.data
          if (j && (j.msg || j.error)) msg = j.msg || j.error
        } catch (e) {
          // 忽略解析失败
        }
        onFail(new Error(msg))
        return
      }
      parser.end()
      onEnd()
    },
    fail: (err) => {
      onFail(new Error((err && err.errMsg) || '请求失败'))
    }
  })

  task.onChunkReceived((res) => {
    try {
      parser.push(decoder.decode(new Uint8Array(res.data), { stream: true }))
    } catch (e) {
      // 解码失败忽略
    }
  })

  return {
    abort: () => {
      if (task && task.abort) task.abort()
    }
  }
}
// #endif

/**
 * 发起一次流式对话
 * @param {object}   opts
 * @param {string}   opts.url           - 完整请求地址
 * @param {object}   opts.body          - 请求体
 * @param {Function} [opts.onReasoning] - 思考增量回调 (text)
 * @param {Function} [opts.onDelta]     - 正文增量回调 (text)
 * @param {Function} [opts.onDone]      - 服务端标记结束回调
 * @param {Function} [opts.onError]     - 错误回调 (Error)
 * @returns {{abort: Function, promise: Promise<void>}}
 */
export function streamChat({ url, body, onReasoning, onDelta, onDone, onError }) {
  let settled = false
  let resolvePromise
  let rejectPromise
  const promise = new Promise((resolve, reject) => {
    resolvePromise = resolve
    rejectPromise = reject
  })

  // 单一收尾：done / 自然结束 → resolve；错误 → reject
  // cached：本次回复是否来自服务端缓存（未消耗 token），透传给 onDone 回调
  function settleOk(cached) {
    if (settled) return
    settled = true
    if (onDone) onDone(!!cached)
    resolvePromise()
  }
  function settleErr(err) {
    if (settled) return
    settled = true
    if (onError) onError(err)
    rejectPromise(err)
  }

  const handlers = { onReasoning, onDelta, onDone: settleOk, onError: settleErr }

  // #ifdef H5
  const task = streamViaFetch({ url, body, handlers, onEnd: settleOk, onFail: settleErr, isFinished: () => settled })
  // #endif

  // #ifndef H5
  const task = streamViaUniRequest({ url, body, handlers, onEnd: settleOk, onFail: settleErr })
  // #endif

  return {
    abort: () => {
      if (settled) return
      // 主动停止：视为正常结束（保留已生成内容），并中断底层连接
      settled = true
      try {
        task.abort()
      } catch (e) {
        // 忽略
      }
      resolvePromise()
    },
    promise
  }
}

export default { streamChat }
