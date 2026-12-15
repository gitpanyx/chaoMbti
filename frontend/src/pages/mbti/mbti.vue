<!-- 潮汕人格鉴定 -->
<template>
  <view class="mbti-container">
    <!-- 背景光斑 -->
    <view class="blob blob-a"></view>
    <view class="blob blob-b"></view>

    <!-- 测试中 -->
    <view v-if="!result">
      <view class="progress-section">
        <view class="progress-bar">
          <view class="progress-fill" :style="{ width: progressPercent + '%' }"></view>
        </view>
        <text class="progress-text">第 {{ currentQ + 1 }}/{{ questions.length }} 题</text>
      </view>

      <view class="question-card" v-if="questions[currentQ]">
        <text class="question-num">Q{{ currentQ + 1 }}</text>
        <text class="question-text">{{ questions[currentQ].text }}</text>
        <view class="options">
          <view
            class="option"
            :class="{ selected: answers[currentQ] === 'A' }"
            @tap="selectAnswer('A')"
          >
            <text class="option-label">A</text>
            <text class="option-text">{{ questions[currentQ].optionA }}</text>
          </view>
          <view
            class="option"
            :class="{ selected: answers[currentQ] === 'B' }"
            @tap="selectAnswer('B')"
          >
            <text class="option-label">B</text>
            <text class="option-text">{{ questions[currentQ].optionB }}</text>
          </view>
          <view
            v-if="questions[currentQ].optionC"
            class="option"
            :class="{ selected: answers[currentQ] === 'C' }"
            @tap="selectAnswer('C')"
          >
            <text class="option-label">C</text>
            <text class="option-text">{{ questions[currentQ].optionC }}</text>
          </view>
        </view>
      </view>

      <view class="nav-row">
        <button class="nav-btn prev-btn" :disabled="currentQ === 0" @tap="prev">上一题</button>
        <button v-if="currentQ < questions.length - 1" class="nav-btn next-btn" @tap="next">下一题</button>
        <button v-else class="nav-btn submit-btn" @tap="submitTest">揭晓答案</button>
      </view>
    </view>

    <!-- 加载中 -->
    <view v-else-if="loading" class="loading-area">
      <text class="loading-emoji">🧐</text>
      <text class="loading-text">正在分析你的潮汕人格...</text>
    </view>

    <!-- 结果展示 -->
    <view v-else class="result-area">
      <text class="result-badge">鉴定结果</text>
      <text class="result-type">{{ result.type }}</text>
      <text class="result-name">{{ result.type_name }}</text>
      <view class="result-desc-card">
        <text class="result-desc">{{ result.desc }}</text>
        <view class="result-scene">
          <text class="scene-icon">🗣</text>
          <text class="scene-text">{{ result.scene }}</text>
        </view>
        <view class="result-scores" v-if="result.scoreDetails && result.scoreDetails.length > 1">
          <view class="scores-title">性格成分分析</view>
          <view class="score-item" v-for="(item, idx) in result.scoreDetails" :key="item.type">
            <text class="score-rank">#{{ idx + 1 }}</text>
            <text class="score-name">{{ item.name }}</text>
            <view class="score-bar-wrap">
              <view class="score-bar-fill" :style="{ width: (item.score / result.scoreDetails[0].score * 100) + '%' }"></view>
            </view>
            <text class="score-val">{{ item.score }}分</text>
          </view>
        </view>
      </view>

      <!-- 性格雷达图 -->
      <view class="radar-card">
        <text class="radar-title">性格雷达</text>
        <canvas
          canvas-id="radarCanvas"
          id="radarCanvas"
          class="radar-canvas"
          :style="{ width: radarSize + 'px', height: radarSize + 'px' }"
        ></canvas>
      </view>

      <!-- 操作入口 -->
      <view class="action-grid">
        <view class="action-item" @tap="openAIChat">
          <text class="action-icon">🧠</text>
          <text class="action-label">{{ ui.readLabel }}</text>
        </view>
        <view class="action-item" @tap="makePoster">
          <text class="action-icon">🖼</text>
          <text class="action-label">生成海报</text>
        </view>
        <view class="action-item" @tap="goArchive">
          <text class="action-icon">📜</text>
          <text class="action-label">人格档案</text>
        </view>
        <view class="action-item" @tap="goRelation">
          <text class="action-icon">💞</text>
          <text class="action-label">人格合盘</text>
        </view>
      </view>

      <button class="restart-btn" @tap="restart">重新鉴定</button>
    </view>

    <!-- 离屏海报画布 -->
    <canvas canvas-id="posterCanvas" id="posterCanvas" class="poster-canvas"></canvas>

    <!-- 海报预览 -->
    <view v-if="showPoster" class="poster-overlay" @tap.self="showPoster = false">
      <view class="poster-panel">
        <image class="poster-img" :src="posterPath" mode="widthFix" />
        <view class="poster-actions">
          <button class="poster-btn save" @tap="savePoster">保存到相册</button>
          <button class="poster-btn close" @tap="showPoster = false">关闭</button>
        </view>
      </view>
    </view>

    <!-- 半屏AI聊天 -->
    <view v-if="showChat" class="chat-overlay" @tap.self="closeAIChat">
      <view class="chat-panel">
        <view class="chat-header">
          <text class="chat-header-title">{{ persona.shopName }}</text>
          <text v-if="quotaText" class="chat-header-quota">{{ quotaText }}</text>
          <text class="chat-close" @tap="closeAIChat">✕</text>
        </view>
        <scroll-view class="chat-body" scroll-y :scroll-into-view="'msg-' + (chatMessages.length - 1)">
          <view v-for="(msg, idx) in chatMessages" :key="idx" :id="'msg-' + idx" class="chat-msg" :class="msg.role">
            <text class="msg-content">{{ msg.content }}</text>
          </view>
          <view v-if="chatLoading" class="chat-msg assistant">
            <text class="msg-content typing">{{ persona.typingText }}</text>
          </view>
        </scroll-view>
        <view class="chat-input-row">
          <input class="chat-input" v-model="chatInput" :placeholder="ui.chatPlaceholder" confirm-type="send" @confirm="sendChatMsg" />
          <button class="chat-send-btn" @tap="sendChatMsg" :disabled="!chatInput.trim() || chatLoading">发送</button>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup>
import { ref, computed, nextTick } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { request } from '@/utils/request.js'
import { fetchQuota } from '@/utils/quota.js'
import { useAuthStore } from '@/stores/auth.js'
import { persona, ui } from '@/utils/ip.js'

const authStore = useAuthStore()

const questions = [
  {
    id: 0,
    text: '聚餐结束，服务员把账单往桌上一放，全场突然开始研究手机屏幕……',
    optionA: '我也加入研究手机的行列，看谁能憋到最后',
    optionB: '"都别动！这顿我请！"——然后回家默默看余额流泪',
    optionC: '提议AA制，掏出手机当场拉群收款'
  },
  {
    id: 1,
    text: '同事："我表哥在腾讯当总监，年薪百万。"你的第一反应是……',
    optionA: '内心翻白眼："你表哥是你表哥，你是你，关你屁事"',
    optionB: '"那算啥！我发小字节跳动VP，上个月还喊我过去当合伙人呢"',
    optionC: '微笑点头"嗯嗯好厉害"，转身就忘了这个人存在'
  },
  {
    id: 2,
    text: '排队半小时，前面突然有人大摇大摆插进来，你……',
    optionA: '直接拍他肩膀："喂，后面排队去，别以为大家没看见"',
    optionB: '心里骂了一万句，但嘴巴像被胶水粘住了，默默忍了',
    optionC: '不动声色找工作人员/保安来处理，省时省力'
  },
  {
    id: 3,
    text: '两个朋友吵架都来找你评理，你听完两边陈述后……',
    optionA: '心里早就有答案了——谁平时对我好我就站谁',
    optionB: '拿出法官架势："你错在A，他错在B，各打五十大板"',
    optionC: '两边都劝和："哎呀多大点事，走走走请你们喝茶"'
  },
  {
    id: 4,
    text: '刚认识的人对你热情得不像话，端茶倒水嘘寒问暖……',
    optionA: '警觉拉满：这人八成要找我借钱/买保险/做微商',
    optionB: '开心到飞起：我果然人见人爱，又收获一枚迷弟/迷妹',
    optionC: '礼貌回应但保持距离，心里默默给这人打标签'
  },
  {
    id: 5,
    text: '刷到一个"月入十万"的副业教程，看起来很诱人……',
    optionA: '打开Excel算投入产出比，查天眼查看公司背景，冷静分析',
    optionB: '已经在脑补辞职信怎么写、别墅买哪栋、游艇叫什么名字了',
    optionC: '先点收藏夹吃灰，想着"有空再研究"，然后就没有然后了'
  },
  {
    id: 6,
    text: '跟人吵了半天，突然发现好像是自己搞错了……',
    optionA: '"我不是那个意思，是你理解有问题"——死也不能认输',
    optionB: '"啊对对对……那啥，今天天气不错哈"——光速转移话题',
    optionC: '"行吧是我搞错了，抱歉哈"——大方承认，反正认错又不掉块肉'
  },
  {
    id: 7,
    text: '深夜独自回家，楼道灯坏了，身后传来脚步声越来越近……',
    optionA: '汗毛倒竖，心跳180，加快脚步头都不敢回',
    optionB: '猛回头大喝一声"谁！"——先发制人，气势不能输',
    optionC: '掏出手机假装打电话："喂老公你到楼下啦？我马上到"'
  },
  {
    id: 8,
    text: '朋友深夜发来消息："兄弟，江湖救急，借两千周转一下……"',
    optionA: '"哎呀太不巧了！我刚交完房租，花呗都还不上了，真的一滴都没有了"',
    optionB: '二话不说转过去，然后默默在备忘录记了一笔：X月X日，两千',
    optionC: '"你拿来干嘛？"——问清楚用途、还款时间再决定借多少'
  },
  {
    id: 9,
    text: '新来的实习生教了三遍还不会，一脸茫然看着你……',
    optionA: '内心OS：这人怎么活到现在的？算了让他自己悟吧',
    optionB: '深吸一口气，换个姿势再讲第四遍，就当修行了',
    optionC: '甩给他一份文档/链接："这个写得很详细，你先看看，有问题再问我"'
  },
  {
    id: 10,
    text: '朋友圈有人转发"不转不是中国人"式的谣言文章，你……',
    optionA: '截图私信他："这假的，下次别转了，显得不太聪明的样子"',
    optionB: '默默划过，心想"算了，跟他讲道理比跟牛弹琴还难"',
    optionC: '直接在评论区甩出辟谣链接，附上一句"下次别信了"，深藏功与名'
  },
  {
    id: 11,
    text: '公司团建玩狼人杀，第一轮你被冤投出局……',
    optionA: '拍桌子站起来："你们这届队友不行，我来分析刚才谁在带节奏"',
    optionB: '松了一口气："太好了不用演了，你们慢慢玩我去拿零食"',
    optionC: '遗言阶段火力全开，把锅甩给最像狼的那个人，死也要拉个垫背的'
  },
  {
    id: 12,
    text: '过年亲戚三连问："工资多少啊？买房了吗？有对象了吗？"',
    optionA: '"阿姨您先喝茶，这些问题我回头做个PPT给您详细汇报"',
    optionB: '"唉别提了……对了您儿子那个公司最近不是也裁员吗？"',
    optionC: '微笑点头"嗯嗯嗯还好还好"，左耳进右耳出，主打一个糊弄学'
  },
  {
    id: 13,
    text: '地铁上有人外放抖音，整节车厢都在听"我应在江湖悠悠"……',
    optionA: '直接走过去："麻烦戴耳机，整个车厢不是你的客厅"',
    optionB: '翻个白眼把耳机音量调到最大，内心已经骂完了对方祖宗十八代',
    optionC: '掏出手机录下来发朋友圈："家人们谁懂啊，遇到地铁外放侠了"'
  },
  {
    id: 14,
    text: '前任突然发微信说"最近还好吗"，你……',
    optionA: '秒回"好得很，刚升职加薪还瘦了十斤"（其实刚吃完泡面在出租屋哭）',
    optionB: '看了半小时，打了删删了打，最后回了个"嗯"',
    optionC: '已读不回，该干嘛干嘛——都前任了还聊个锤子'
  }
]

const currentQ = ref(0)
const answers = ref(new Array(questions.length).fill(null))
const result = ref(null)
const loading = ref(false)

const progressPercent = computed(() => ((currentQ.value + 1) / questions.length) * 100)

function selectAnswer(choice) {
  answers.value[currentQ.value] = choice
  if (currentQ.value < questions.length - 1) {
    setTimeout(() => { currentQ.value++ }, 300)
  }
}

function prev() {
  if (currentQ.value > 0) currentQ.value--
}

function next() {
  if (currentQ.value < questions.length - 1) currentQ.value++
}

// 本地评分数据（与后端保持一致，API 不可用时兜底）
const typeMap = {
  0: { A: '咸涩佬', B: '大头好脸', C: '精钻仔' },
  1: { A: '阴心人', B: '大炮嘴', C: '大柴' },
  2: { A: '猴囝心性', B: '大柴', C: '精钻仔' },
  3: { A: '大细目', B: '硬虎', C: '怂仔' },
  4: { A: '阴心人', B: '大头好脸', C: '硬虎' },
  5: { A: '精钻仔', B: '大炮嘴', C: '大柴' },
  6: { A: '硬虎', B: '怂仔', C: '大细目' },
  7: { A: '怂仔', B: '猴囝心性', C: '精钻仔' },
  8: { A: '咸涩佬', B: '精钻仔', C: '硬虎' },
  9: { A: '大细目', B: '大柴', C: '猴囝心性' },
  10: { A: '猴囝心性', B: '大柴', C: '精钻仔' },
  11: { A: '硬虎', B: '怂仔', C: '阴心人' },
  12: { A: '精钻仔', B: '咸涩佬', C: '阴心人' },
  13: { A: '猴囝心性', B: '阴心人', C: '大炮嘴' },
  14: { A: '大头好脸', B: '大细目', C: '硬虎' }
}

const secondaryMap = {
  0: { A: '精钻仔', B: '大炮嘴', C: '咸涩佬' },
  1: { A: '大头好脸', B: '猴囝心性', C: '阴心人' },
  2: { A: '怂仔', B: '阴心人', C: '硬虎' },
  3: { A: '咸涩佬', B: '精钻仔', C: '大细目' },
  4: { A: '猴囝心性', B: '硬虎', C: '精钻仔' },
  5: { A: '大细目', B: '怂仔', C: '怂仔' },
  6: { A: '大炮嘴', B: '猴囝心性', C: '大柴' },
  7: { A: '大柴', B: '大细目', C: '大头好脸' },
  8: { A: '猴囝心性', B: '大炮嘴', C: '大柴' },
  9: { A: '大炮嘴', B: '硬虎', C: '精钻仔' },
  10: { A: '大头好脸', B: '阴心人', C: '硬虎' },
  11: { A: '大炮嘴', B: '大柴', C: '精钻仔' },
  12: { A: '阴心人', B: '大细目', C: '怂仔' },
  13: { A: '硬虎', B: '怂仔', C: '大头好脸' },
  14: { A: '大炮嘴', B: '怂仔', C: '阴心人' }
}

// 次次权重表（三选项版新增，命中 +1，让每个选项影响 3 个标签）
const tertiaryMap = {
  0: { A: '怂仔', B: '大细目', C: '硬虎' },
  1: { A: '怂仔', B: '大头好脸', C: '怂仔' },
  2: { A: '大炮嘴', B: '阴心人', C: '大头好脸' },
  3: { A: '怂仔', B: '大柴', C: '大头好脸' },
  4: { A: '怂仔', B: '猴囝心性', C: '大柴' },
  5: { A: '咸涩佬', B: '大头好脸', C: '阴心人' },
  6: { A: '大头好脸', B: '精钻仔', C: '猴囝心性' },
  7: { A: '阴心人', B: '大炮嘴', C: '怂仔' },
  8: { A: '阴心人', B: '大头好脸', C: '大细目' },
  9: { A: '阴心人', B: '怂仔', C: '硬虎' },
  10: { A: '大头好脸', B: '怂仔', C: '猴囝心性' },
  11: { A: '猴囝心性', B: '阴心人', C: '大炮嘴' },
  12: { A: '怂仔', B: '猴囝心性', C: '大柴' },
  13: { A: '大炮嘴', B: '阴心人', C: '精钻仔' },
  14: { A: '猴囝心性', B: '大柴', C: '精钻仔' }
}

const typeInfo = {
  '咸涩佬': {
    name: '咸涩佬（giam5 siab4 lao2）',
    desc: '一分钱能攥出汗，买菜讲价能从早市讲到收摊。请人喝杯茶都要算水费，微信红包永远只抢不发。座右铭：钱不是省出来的——是抠出来的。',
    scene: '「伊个咸涩佬，请人食杯茶都唔愿」（他这个人特别抠门，请人喝杯茶都不愿意）',
  },
  '大炮嘴': {
    name: '大炮嘴（dua7 pao3 cui3）',
    desc: '满嘴跑高铁，认识的大佬遍布全球五百强，做成的项目加起来能绕银河系三圈——可惜全在嘴里。',
    scene: '「勿听伊个大炮嘴，伊无变做到」（别听他吹牛，他做不到的）',
  },
  '大柴': {
    name: '大柴（dua7 ca5）',
    desc: '别人笑话说完了你才开始咧嘴，吵架输了三天后才想到怎么回怼。',
    scene: '「伊个人过大柴，讲了三遍还唔知」（他反应太慢了，说了三遍还不明白）',
  },
  '猴囝心性': {
    name: '猴囝心性（gao5 gian2 sim1 sên3）',
    desc: '等红灯超过十秒就开始抖腿，看别人打字慢恨不得抢过键盘。',
    scene: '「你个猴囝心性，迈急，慢慢来」（你这急性子，别急，慢慢来）'
  },
  '大细目': {
    name: '大细目（dua7 soi3 mag8）',
    desc: '喜欢的人放屁都是香的，讨厌的人呼吸都是污染环境；看人下菜碟。',
    scene: '「伊个大细目，对阿弟好，对阿妹孬」（他偏心眼，对弟弟好，对妹妹不好）',
  },
  '阴心人': {
    name: '阴心人（im1 sim1 nang5）',
    desc: '脸上春风拂面，心里已经给你写好了八十集宫斗剧本。',
    scene: '「伊是个阴心人，你着小心」（他是个有心机的人，你要小心）',
  },
  '大头好脸': {
    name: '大头好脸（dua7 tao5 haon3 liêng2）',
    desc: '出门可以忘带钥匙但不能忘带气场，请客必须去最贵的店哪怕下个月吃土。',
    scene: '「伊个大头好脸，输人唔输阵」（他特别爱面子，输人不输阵）',
  },
  '怂仔': {
    name: '怂仔（song2 gian2）',
    desc: '遇到冲突第一反应是隐身，别人嗓门大一点你就开始思考人生意义。',
    scene: '「伊个人过怂，有问题就畏缩」（他太怂了，遇到问题就退缩）',
  },
  '精钻仔': {
    name: '精钻仔（zêng1 zeng3 gian2）',
    desc: '脑回路比迷宫还复杂，凡事都要算到小数点后八位，从不做亏本买卖。',
    scene: '「伊个精钻仔，做生理过会赚」（他是个精明的家伙，做生意特别会赚钱）',
  },
  '硬虎': {
    name: '硬虎（ngên6 houn2）',
    desc: '认定的道理就算全世界反对也要硬扛到底，错了？不存在的。',
    scene: '「伊个硬虎，说一不二，免想改变伊」（他倔得很，说一不二，别想改变他）',
  }
}

function computeLocal(ansList) {
  const scores = {}
  for (const key in typeInfo) { scores[key] = 0 }

  for (const a of ansList) {
    const m = typeMap[a.q]
    if (m) {
      const t = m[a.choice]
      if (t) scores[t] = (scores[t] || 0) + 3
    }
    const s = secondaryMap[a.q]
    if (s) {
      const t = s[a.choice]
      if (t) scores[t] = (scores[t] || 0) + 1
    }
    const t3 = tertiaryMap[a.q]
    if (t3) {
      const t = t3[a.choice]
      if (t) scores[t] = (scores[t] || 0) + 1
    }
  }

  const ranked = Object.entries(scores)
    .filter(([, v]) => v > 0)
    .sort(([, a], [, b]) => b - a)

  const best = ranked.length > 0 ? ranked[0][0] : ''
  const info = typeInfo[best]

  const scoreDetails = ranked.slice(0, 5).map(([k, v]) => ({
    type: k,
    name: typeInfo[k] ? typeInfo[k].name : k,
    score: v
  }))

  return {
    type: best,
    type_name: info ? info.name : best,
    scores: scores,
    scoreDetails: scoreDetails,
    desc: info ? info.desc : '',
    scene: info ? info.scene : ''
  }
}

async function submitTest() {
  const unanswered = answers.value.filter(a => a === null).length
  if (unanswered > 0) {
    uni.showToast({ title: `还有 ${unanswered} 题未回答`, icon: 'none' })
    return
  }
  loading.value = true

  const ansList = answers.value.map((choice, q) => ({ q, choice }))

  let finalResult = null
  const apiResult = await request('/api/v1/mbti/test', 'POST', { answers: ansList })
  if (apiResult.ok && apiResult.data && apiResult.data.code === 0) {
    finalResult = apiResult.data.data
  } else {
    try {
      finalResult = computeLocal(ansList)
    } catch (e) {
      uni.showToast({ title: '计算出错，请重试', icon: 'none' })
      loading.value = false
      return
    }
  }

  result.value = finalResult
  loading.value = false

  // 结果持久化 + 绘制雷达图
  saveAssessment(finalResult, ansList)
  nextTick(() => setTimeout(() => drawRadar(finalResult), 150))
}

// ==================== 结果持久化 ====================
/** 登录后把本次测评结果存入「人格档案」 */
async function saveAssessment(r, ansList) {
  if (!authStore.token) return
  await request('/api/v1/assessment', 'POST', {
    label: r.type,
    name: r.type_name || '',
    secondary: '',
    scores: r.scores || {},
    answers: ansList
  })
}

// ==================== 性格雷达图 ====================
const radarSize = ref(240)

function initRadarSize() {
  try {
    const info = uni.getSystemInfoSync()
    radarSize.value = Math.floor(info.windowWidth * 0.62)
  } catch (e) {
    radarSize.value = 240
  }
}

function drawRadar(r) {
  const details = (r && r.scoreDetails) || []
  if (details.length < 3) return

  const size = radarSize.value
  const cx = size / 2
  const cy = size / 2
  const R = size / 2 - 40
  const n = details.length
  const maxScore = details[0].score || 1

  const ctx = uni.createCanvasContext('radarCanvas')

  // 背景网格（4 层）
  for (let layer = 1; layer <= 4; layer++) {
    const rr = (R * layer) / 4
    ctx.beginPath()
    for (let i = 0; i < n; i++) {
      const ang = -Math.PI / 2 + (i * 2 * Math.PI) / n
      const x = cx + rr * Math.cos(ang)
      const y = cy + rr * Math.sin(ang)
      if (i === 0) ctx.moveTo(x, y)
      else ctx.lineTo(x, y)
    }
    ctx.closePath()
    ctx.setStrokeStyle('rgba(45, 212, 191, 0.35)')
    ctx.setLineWidth(1)
    ctx.stroke()
  }

  // 轴线
  for (let i = 0; i < n; i++) {
    const ang = -Math.PI / 2 + (i * 2 * Math.PI) / n
    ctx.beginPath()
    ctx.moveTo(cx, cy)
    ctx.lineTo(cx + R * Math.cos(ang), cy + R * Math.sin(ang))
    ctx.setStrokeStyle('rgba(45, 212, 191, 0.35)')
    ctx.stroke()
  }

  // 数据区域
  ctx.beginPath()
  for (let i = 0; i < n; i++) {
    const ang = -Math.PI / 2 + (i * 2 * Math.PI) / n
    const ratio = details[i].score / maxScore
    const x = cx + R * ratio * Math.cos(ang)
    const y = cy + R * ratio * Math.sin(ang)
    if (i === 0) ctx.moveTo(x, y)
    else ctx.lineTo(x, y)
  }
  ctx.closePath()
  ctx.setFillStyle('rgba(14, 165, 233, 0.24)')
  ctx.fill()
  ctx.setStrokeStyle('#0ea5e9')
  ctx.setLineWidth(2)
  ctx.stroke()

  // 顶点 + 维度名
  for (let i = 0; i < n; i++) {
    const ang = -Math.PI / 2 + (i * 2 * Math.PI) / n
    const ratio = details[i].score / maxScore
    const px = cx + R * ratio * Math.cos(ang)
    const py = cy + R * ratio * Math.sin(ang)
    ctx.beginPath()
    ctx.arc(px, py, 4, 0, 2 * Math.PI)
    ctx.setFillStyle('#0ea5a4')
    ctx.fill()

    const lx = cx + (R + 22) * Math.cos(ang)
    const ly = cy + (R + 22) * Math.sin(ang)
    ctx.setFillStyle('#0f766e')
    ctx.setFontSize(12)
    ctx.setTextAlign('center')
    ctx.setTextBaseline('middle')
    ctx.fillText(details[i].type, lx, ly)
  }

  ctx.draw()
}

// ==================== 分享海报 ====================
const showPoster = ref(false)
const posterPath = ref('')

function makePoster() {
  const r = result.value
  if (!r) return
  uni.showLoading({ title: '生成中...' })

  const W = 375
  const H = 600
  const ctx = uni.createCanvasContext('posterCanvas')

  // 背景
  const grad = ctx.createLinearGradient(0, 0, 0, H)
  grad.addColorStop(0, '#2dd4bf')
  grad.addColorStop(0.5, '#0ea5e9')
  grad.addColorStop(1, '#0f766e')
  ctx.setFillStyle(grad)
  ctx.fillRect(0, 0, W, H)

  // 顶部小字
  ctx.setFillStyle('rgba(255,255,255,0.85)')
  ctx.setFontSize(14)
  ctx.setTextAlign('center')
  ctx.fillText('潮汕人格鉴定', W / 2, 60)

  // 主类型
  ctx.setFillStyle('#ffffff')
  ctx.setFontSize(52)
  ctx.setTextAlign('center')
  ctx.fillText(r.type, W / 2, 150)

  // 拼音名
  ctx.setFillStyle('rgba(255,255,255,0.9)')
  ctx.setFontSize(15)
  ctx.fillText(r.type_name || '', W / 2, 190)

  // 描述卡片
  ctx.setFillStyle('rgba(255,255,255,0.95)')
  ctx.fillRect(30, 230, W - 60, 210)

  ctx.setFillStyle('#333')
  ctx.setFontSize(14)
  ctx.setTextAlign('left')
  const desc = (r.desc || '').replace(/\n+/g, ' ').slice(0, 90)
  wrapText(ctx, desc, 48, 265, W - 96, 22)

  // 场景俗语
  ctx.setFillStyle('#0f766e')
  ctx.setFontSize(13)
  ctx.fillText('「' + (r.scene || '') + '」', 48, 400)

  // 底部信息
  ctx.setFillStyle('rgba(255,255,255,0.9)')
  ctx.setTextAlign('center')
  ctx.setFontSize(14)
  ctx.fillText('扫码来测测你是哪种潮汕人', W / 2, 500)
  ctx.setFillStyle('rgba(255,255,255,0.7)')
  ctx.setFontSize(12)
  ctx.fillText(persona.slogan, W / 2, 528)

  ctx.draw(false, () => {
    setTimeout(() => {
      uni.canvasToTempFilePath({
        canvasId: 'posterCanvas',
        x: 0,
        y: 0,
        width: W,
        height: H,
        destWidth: W * 2,
        destHeight: H * 2,
        success: (res) => {
          uni.hideLoading()
          posterPath.value = res.tempFilePath
          showPoster.value = true
        },
        fail: () => {
          uni.hideLoading()
          uni.showToast({ title: '海报生成失败', icon: 'none' })
        }
      })
    }, 300)
  })
}

/** 简单文本换行 */
function wrapText(ctx, text, x, y, maxWidth, lineHeight) {
  let line = ''
  let cy = y
  for (let i = 0; i < text.length; i++) {
    const test = line + text[i]
    if (ctx.measureText(test).width > maxWidth && line) {
      ctx.fillText(line, x, cy)
      line = text[i]
      cy += lineHeight
    } else {
      line = test
    }
  }
  if (line) ctx.fillText(line, x, cy)
}

function savePoster() {
  uni.saveImageToPhotosAlbum({
    filePath: posterPath.value,
    success: () => uni.showToast({ title: '已保存到相册', icon: 'success' }),
    fail: () => uni.showToast({ title: '保存失败，请授权相册权限', icon: 'none' })
  })
}

function goArchive() {
  uni.navigateTo({ url: '/pages/archive/archive' })
}

function goRelation() {
  uni.navigateTo({ url: '/pages/relation/relation' })
}

function restart() {
  answers.value = new Array(questions.length).fill(null)
  currentQ.value = 0
  result.value = null
  chatMessages.value = []
  chatInput.value = ''
  showChat.value = false
  showPoster.value = false
  posterPath.value = ''
}

onLoad(() => {
  initRadarSize()
})

// ==================== AI 聊天逻辑 ====================
const showChat = ref(false)
const chatInput = ref('')
const chatMessages = ref([])
const chatLoading = ref(false)

// 今日剩余额度
const quota = ref(null)
const quotaText = computed(() => {
  if (!quota.value) return ''
  return `今日剩余额度 ¥${quota.value.remaining.toFixed(2)} / ¥${quota.value.budget.toFixed(2)}`
})

async function refreshQuota() {
  quota.value = await fetchQuota()
}

function openAIChat() {
  showChat.value = true
  refreshQuota()
  if (chatMessages.value.length === 0) {
    // 首次问候
    chatMessages.value.push({
      role: 'assistant',
      content: '来，坐下慢慢聊。你测出来是' + result.value.type + '，有意思！你觉得自己是不是这样的人？'
    })
  }
}

function closeAIChat() {
  showChat.value = false
}

async function sendChatMsg() {
  const text = chatInput.value.trim()
  if (!text || chatLoading.value) return

  chatInput.value = ''
  chatMessages.value.push({ role: 'user', content: text })
  chatLoading.value = true

  // 构建 answers 数组
  const ansList = answers.value.map((choice, q) => ({ q, choice }))

  // 构建消息历史（去掉 system，只传 user/assistant）
  const messages = chatMessages.value
    .filter(m => m.role === 'user' || m.role === 'assistant')
    .map(m => ({ role: m.role, content: m.content }))

  const apiResult = await request('/api/v1/personality/chat', 'POST', {
    label: result.value.type,
    answers: ansList,
    scores: result.value.scores,
    messages: messages,
    stream: false
  })

  chatLoading.value = false

  if (apiResult.ok && apiResult.data && apiResult.data.choices && apiResult.data.choices.length > 0) {
    const reply = apiResult.data.choices[0].message.content
    chatMessages.value.push({ role: 'assistant', content: reply })
  } else if (apiResult.data && apiResult.data.msg) {
    // 额度耗尽 / 限流等后端错误提示
    chatMessages.value.push({ role: 'assistant', content: apiResult.data.msg })
  } else {
    // 兜底回复
    chatMessages.value.push({ role: 'assistant', content: '后生仔，今日信号唔好，你等一下再来讲～（网络出了点问题，稍后再试）' })
  }

  refreshQuota()
}
</script>

<style lang="scss" scoped>
.mbti-container {
  position: relative;
  padding: 32rpx;
  min-height: 100vh;
  overflow: hidden;
  background: linear-gradient(170deg, #eef4f8 0%, #f6f7fb 45%, #fdf1f5 100%);
}

/* 背景光斑 */
.blob {
  position: absolute;
  border-radius: 50%;
  filter: blur(70rpx);
  opacity: 0.5;
  z-index: 0;
  pointer-events: none;
}
.blob-a { width: 400rpx; height: 400rpx; top: -140rpx; right: -120rpx; background: #99f6e4; }
.blob-b { width: 340rpx; height: 340rpx; bottom: 200rpx; left: -150rpx; background: #bae6fd; }

.progress-section {
  position: relative;
  z-index: 1;
  margin-bottom: 40rpx;
}

.progress-bar {
  height: 12rpx;
  background: rgba(15, 23, 42, 0.08);
  border-radius: 999rpx;
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  background: linear-gradient(90deg, #2dd4bf, #0ea5e9);
  border-radius: 999rpx;
  transition: width 0.4s;
}

.progress-text {
  display: block;
  text-align: center;
  color: #64748b;
  font-size: 26rpx;
  margin-top: 16rpx;
}

.question-card {
  position: relative;
  z-index: 1;
  background: rgba(255, 255, 255, 0.72);
  backdrop-filter: blur(20px);
  border: 1rpx solid rgba(255, 255, 255, 0.85);
  border-radius: 32rpx;
  padding: 40rpx;
  margin-bottom: 40rpx;
  box-shadow: 0 12rpx 40rpx rgba(15, 23, 42, 0.07);
}

.question-num {
  display: inline-block;
  background: linear-gradient(135deg, #2dd4bf, #0ea5e9);
  color: #fff;
  font-size: 24rpx;
  font-weight: bold;
  padding: 6rpx 22rpx;
  border-radius: 999rpx;
  margin-bottom: 24rpx;
}

.question-text {
  font-size: 34rpx;
  font-weight: 600;
  color: #0f172a;
  display: block;
  margin-bottom: 36rpx;
  line-height: 1.6;
}

.options {
  display: flex;
  flex-direction: column;
  gap: 20rpx;
}

.option {
  display: flex;
  align-items: flex-start;
  padding: 24rpx;
  border: 2rpx solid rgba(15, 23, 42, 0.08);
  border-radius: 20rpx;
  transition: all 0.3s;
  background: rgba(255, 255, 255, 0.6);

  &.selected {
    background: linear-gradient(135deg, #2dd4bf, #0ea5e9);
    border-color: transparent;
    box-shadow: 0 10rpx 24rpx rgba(14, 165, 233, 0.24);

    .option-label { background: rgba(255, 255, 255, 0.9); color: #0ea5a4; }
    .option-text { color: #fff; }
  }
}

.option-label {
  width: 44rpx;
  height: 44rpx;
  border-radius: 50%;
  background: rgba(15, 23, 42, 0.08);
  color: #64748b;
  font-size: 26rpx;
  font-weight: bold;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  margin-right: 20rpx;
  transition: all 0.3s;
}

.option-text {
  font-size: 28rpx;
  color: #475569;
  line-height: 1.6;
  flex: 1;
  transition: color 0.3s;
}

.nav-row {
  position: relative;
  z-index: 1;
  display: flex;
  justify-content: space-between;
}

.nav-btn {
  padding: 20rpx 48rpx;
  border-radius: 999rpx;
  font-size: 28rpx;
  border: none;
  transition: all 0.3s;

  &::after { border: none; }
}

.prev-btn {
  background: rgba(255, 255, 255, 0.8);
  color: #64748b;
}

.next-btn {
  background: linear-gradient(135deg, #2dd4bf, #0ea5e9);
  color: #fff;
  font-weight: 600;
  box-shadow: 0 10rpx 24rpx rgba(14, 165, 233, 0.24);
}

.submit-btn {
  background: linear-gradient(135deg, #2dd4bf, #0ea5e9);
  color: #fff;
  font-weight: 600;
  flex: 1;
  margin-left: 20rpx;
  box-shadow: 0 10rpx 24rpx rgba(14, 165, 233, 0.24);
}

/* 加载中 */
.loading-area {
  position: relative;
  z-index: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 120rpx 0;
}

.loading-emoji {
  font-size: 80rpx;
}

.loading-text {
  color: #64748b;
  font-size: 28rpx;
  margin-top: 24rpx;
  animation: pulse 1.5s ease-in-out infinite;
}

@keyframes pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.5; }
}

/* 结果展示 */
.result-area {
  position: relative;
  z-index: 1;
  text-align: center;
  padding: 40rpx 0;
}

.result-badge {
  display: inline-block;
  background: rgba(14, 165, 164, 0.12);
  color: #0f766e;
  font-size: 26rpx;
  padding: 8rpx 28rpx;
  border-radius: 999rpx;
  margin-bottom: 40rpx;
}

.result-type {
  display: block;
  font-size: 72rpx;
  font-weight: 900;
  color: #0f172a;
  letter-spacing: 6rpx;
}

.result-name {
  display: block;
  font-size: 30rpx;
  color: #64748b;
  margin: 12rpx 0 36rpx;
}

.result-desc-card {
  background: rgba(255, 255, 255, 0.75);
  backdrop-filter: blur(20px);
  border: 1rpx solid rgba(255, 255, 255, 0.85);
  border-radius: 32rpx;
  padding: 36rpx;
  margin: 0 20rpx 40rpx;
  text-align: left;
  box-shadow: 0 12rpx 40rpx rgba(15, 23, 42, 0.06);
}

.result-desc {
  font-size: 30rpx;
  color: #1e293b;
  line-height: 1.8;
  display: block;
}

.result-scene {
  display: flex;
  align-items: flex-start;
  margin-top: 24rpx;
  padding-top: 24rpx;
  border-top: 2rpx dashed rgba(15, 23, 42, 0.08);
}

.scene-icon {
  font-size: 36rpx;
  margin-right: 12rpx;
  flex-shrink: 0;
}

.scene-text {
  font-size: 28rpx;
  color: #0ea5a4;
  line-height: 1.6;
  font-style: italic;
}

/* AI 聊天入口 */
.ai-chat-entry {
  background: rgba(255, 255, 255, 0.7);
  border: 1rpx solid rgba(255, 255, 255, 0.8);
  border-radius: 24rpx;
  padding: 24rpx 32rpx;
  margin: 0 20rpx 28rpx;
  display: flex;
  align-items: center;
  transition: all 0.3s;

  &:active {
    background: rgba(255, 255, 255, 0.9);
    transform: scale(0.98);
  }
}

.ai-icon {
  font-size: 40rpx;
  margin-right: 16rpx;
}

.ai-label {
  font-size: 28rpx;
  color: #0f172a;
  font-weight: 600;
  flex: 1;
  text-align: left;
}

.ai-arrow {
  font-size: 28rpx;
  color: #cbd5e1;
}

.restart-btn {
  position: relative;
  z-index: 1;
  background: rgba(255, 255, 255, 0.8);
  color: #0f766e;
  border: 2rpx solid rgba(14, 165, 164, 0.3);
  border-radius: 999rpx;
  font-size: 28rpx;
  padding: 20rpx 60rpx;
  display: inline-block;

  &::after { border: none; }
}

.result-scores {
  margin-top: 24rpx;
  padding-top: 24rpx;
  border-top: 2rpx dashed rgba(15, 23, 42, 0.08);
}

.scores-title {
  font-size: 26rpx;
  color: #0ea5a4;
  font-weight: bold;
  margin-bottom: 16rpx;
}

.score-item {
  display: flex;
  align-items: center;
  margin-bottom: 12rpx;
}

.score-rank {
  font-size: 24rpx;
  color: #0ea5a4;
  font-weight: bold;
  width: 48rpx;
  flex-shrink: 0;
}

.score-name {
  font-size: 24rpx;
  color: #64748b;
  width: 200rpx;
  flex-shrink: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.score-bar-wrap {
  flex: 1;
  height: 12rpx;
  background: rgba(15, 23, 42, 0.07);
  border-radius: 999rpx;
  margin: 0 16rpx;
  overflow: hidden;
}

.score-bar-fill {
  height: 100%;
  background: linear-gradient(90deg, #2dd4bf, #0ea5e9);
  border-radius: 999rpx;
  transition: width 0.8s ease;
}

.score-val {
  font-size: 22rpx;
  color: #0f766e;
  font-weight: bold;
  width: 60rpx;
  flex-shrink: 0;
  text-align: right;
}

/* ==================== 半屏聊天 ==================== */
.chat-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(15, 23, 42, 0.42);
  z-index: 999;
  display: flex;
  align-items: flex-end;
}

.chat-panel {
  width: 100%;
  height: 80vh;
  background: linear-gradient(170deg, #eef4f8 0%, #f6f7fb 45%, #fdf1f5 100%);
  border-radius: 36rpx 36rpx 0 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.chat-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 28rpx 32rpx;
  background: rgba(255, 255, 255, 0.72);
  backdrop-filter: blur(20px);
  border-bottom: 1rpx solid rgba(15, 23, 42, 0.05);
  flex-shrink: 0;
}

.chat-header-title {
  font-size: 32rpx;
  color: #0f172a;
  font-weight: 700;
}

.chat-header-quota {
  flex: 1;
  text-align: right;
  margin-right: 16rpx;
  font-size: 22rpx;
  color: #94a3b8;
}

.chat-close {
  font-size: 36rpx;
  color: #94a3b8;
  padding: 8rpx;
}

.chat-body {
  flex: 1;
  padding: 24rpx;
  overflow-y: auto;
}

.chat-msg {
  margin-bottom: 20rpx;
  display: flex;

  &.user {
    justify-content: flex-end;

    .msg-content {
      background: linear-gradient(135deg, #2dd4bf, #0ea5e9);
      color: #fff;
      max-width: 75%;
      padding: 16rpx 24rpx;
      border-radius: 24rpx 6rpx 24rpx 24rpx;
      font-size: 28rpx;
      line-height: 1.6;
      box-shadow: 0 8rpx 20rpx rgba(14, 165, 233, 0.18);
    }
  }

  &.assistant {
    justify-content: flex-start;

    .msg-content {
      background: rgba(255, 255, 255, 0.85);
      color: #1e293b;
      max-width: 85%;
      padding: 16rpx 24rpx;
      border-radius: 6rpx 24rpx 24rpx 24rpx;
      font-size: 28rpx;
      line-height: 1.6;
      border: 1rpx solid rgba(255, 255, 255, 0.9);
      box-shadow: 0 6rpx 18rpx rgba(15, 23, 42, 0.05);
    }
  }
}

.msg-content.typing {
  color: #0ea5a4;
  font-style: italic;
  font-size: 26rpx;
}

.chat-input-row {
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
  height: 72rpx;
  background: rgba(15, 23, 42, 0.05);
  border-radius: 999rpx;
  padding: 0 28rpx;
  color: #0f172a;
  font-size: 28rpx;
  margin-right: 16rpx;
}

.chat-send-btn {
  width: 120rpx;
  height: 72rpx;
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
  line-height: 72rpx;
  box-shadow: 0 8rpx 20rpx rgba(14, 165, 233, 0.22);

  &::after { border: none; }

  &[disabled] {
    opacity: 0.4;
    box-shadow: none;
  }
}

/* ==================== 性格雷达图 ==================== */
.radar-card {
  position: relative;
  z-index: 1;
  background: rgba(255, 255, 255, 0.72);
  backdrop-filter: blur(20px);
  border: 1rpx solid rgba(255, 255, 255, 0.85);
  border-radius: 32rpx;
  padding: 32rpx;
  margin: 0 20rpx 40rpx;
  display: flex;
  flex-direction: column;
  align-items: center;
  box-shadow: 0 12rpx 40rpx rgba(15, 23, 42, 0.06);
}

.radar-title {
  font-size: 28rpx;
  font-weight: bold;
  color: #0ea5a4;
  align-self: flex-start;
  margin-bottom: 16rpx;
}

.radar-canvas {
  display: block;
}

/* ==================== 操作入口 ==================== */
.action-grid {
  position: relative;
  z-index: 1;
  display: flex;
  justify-content: space-around;
  margin: 0 20rpx 40rpx;
}

.action-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  flex: 1;
  transition: transform 0.2s;

  &:active {
    transform: scale(0.92);
  }
}

.action-icon {
  font-size: 52rpx;
  width: 96rpx;
  height: 96rpx;
  border-radius: 28rpx;
  background: rgba(255, 255, 255, 0.75);
  border: 1rpx solid rgba(255, 255, 255, 0.9);
  box-shadow: 0 8rpx 24rpx rgba(15, 23, 42, 0.06);
  display: flex;
  align-items: center;
  justify-content: center;
}

.action-label {
  font-size: 22rpx;
  color: #475569;
  margin-top: 12rpx;
}

/* ==================== 海报 ==================== */
.poster-canvas {
  position: fixed;
  left: -2000px;
  top: 0;
  width: 375px;
  height: 600px;
}

.poster-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.75);
  z-index: 1000;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
}

.poster-panel {
  width: 70%;
  display: flex;
  flex-direction: column;
  align-items: center;
}

.poster-img {
  width: 100%;
  border-radius: 16rpx;
}

.poster-actions {
  display: flex;
  gap: 24rpx;
  margin-top: 40rpx;
}

.poster-btn {
  font-size: 28rpx;
  border-radius: 40rpx;
  padding: 18rpx 48rpx;
  border: none;

  &.save {
    background: linear-gradient(135deg, #2dd4bf, #0ea5e9);
    color: #fff;
    font-weight: bold;
    box-shadow: 0 8rpx 20rpx rgba(14, 165, 233, 0.28);
  }

  &.close {
    background: rgba(255, 255, 255, 0.2);
    color: #fff;
  }
}
</style>
