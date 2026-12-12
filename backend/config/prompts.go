// Package config 人格鉴定的 Prompt 构建逻辑
package config

import (
	"fmt"
	"strings"
)

// PersonalityAnswer 单题答案
type PersonalityAnswer struct {
	Q      int    `json:"q"`
	Choice string `json:"choice"`
}

// PersonalityLabelInfo 人格标签完整信息
type PersonalityLabelInfo struct {
	Key    string // 标签key（如 咸涩佬）
	Name   string // 普通话名称
	Desc   string // 性格描述
	Scene  string // 潮汕话俗语+翻译
	Traits string // 核心特质
	Advice string // 生活建议
}

// AllPersonalityLabels 全部10种潮汕人格标签
var AllPersonalityLabels = map[string]PersonalityLabelInfo{
	"咸涩佬": {
		Key:    "咸涩佬",
		Name:   "咸涩佬（ham4 sip8 lao2）—— 当代葛朗台潮汕分台",
		Desc:   "一分钱能攥出汗，买菜讲价能从早市讲到收摊。请人喝杯茶都要算水费，微信红包永远只抢不发。你的座右铭：钱不是省出来的——是抠出来的。",
		Scene:  "「伊个咸涩佬，请人食杯茶都唔愿」（他这个人特别抠门，请人喝杯茶都不愿意）",
		Traits: "精打细算、谨慎保守、对金钱极度敏感，但其实内心深处是对安全感的极度渴望。早年潮汕人多经商，经历过大起大落，「咸涩」本质是一种自我保护。",
		Advice: "该省省该花花，偶尔请朋友喝杯茶，钱能再挣，人情攒不住。",
	},
	"大奅嘴": {
		Key:    "大奅嘴",
		Name:   "大炮嘴（dua7 pao3 zui2）—— 人形自走吹风机",
		Desc:   "满嘴跑高铁，认识的大佬遍布全球五百强，做成的项目加起来能绕银河系三圈——可惜全在嘴里。你的人生简历要是能兑现十分之一，福布斯榜都得给你单开一页。",
		Scene:  "「勿听伊个大奅嘴，伊无变做到」（别听他吹牛，他做不到的）",
		Traits: "善于表达、社交能力强、渴望被认可，但有时言过其实。潮汕商帮文化中，「会讲话」是本事，但「会做事」才是根本。",
		Advice: "你的口才是天赋，但记住「讲得出要做得到」，实干才能让吹过的牛都实现。",
	},
	"柴浪": {
		Key:    "柴浪",
		Name:   "柴浪（ca5 long7）—— 反射弧可绕地球两圈",
		Desc:   "别人笑话说完了你才开始咧嘴，吵架输了三天后才想到怎么回怼。不是智商问题，是你的大脑还在用2G网络加载这个世界。",
		Scene:  "「伊个人过柴浪，讲了三遍还唔知」（他反应太慢了，说了三遍还不明白）",
		Traits: "慢热温和、不争不抢、内心其实很细腻，只是需要更多时间消化信息。潮汕人的「慢工夫」文化在你身上体现为一种从容。",
		Advice: "慢不是错，但在重要场合可以试着提前准备，给自己多一些反应时间。",
	},
	"猴囝心性": {
		Key:    "猴囝心性",
		Name:   "猴囝心性（gau5 gian2 sim1 sian3）—— 急性子晚期",
		Desc:   "等红灯超过十秒就开始抖腿，看别人打字慢恨不得抢过键盘。你的人生信条：要么快，要么死。外卖超时五分钟对你来说堪比世界末日。",
		Scene:  "「你个猴囝心性，迈急，慢慢来」（你这急性子，别急，慢慢来）",
		Traits: "执行力强、效率至上、天生领导者潜质，但也容易因为急躁而忽略细节。潮汕人「敢闯敢拼」的精神在你身上表现为一种速度。",
		Advice: "快是优势，但有些事情急不来——泡工夫茶要等水滚，做人也要学会等一等。",
	},
	"大细目": {
		Key:    "大细目",
		Name:   "大细目（dua7 soi3 mag8）—— 双标艺术家",
		Desc:   "喜欢的人放屁都是香的，讨厌的人呼吸都是污染环境。你的公平正义观高度灵活，唯一不变的标准就是——看人下菜碟。",
		Scene:  "「伊个大细目，对阿弟好，对阿妹孬」（他偏心眼，对弟弟好，对妹妹不好）",
		Traits: "重感情、讲义气、对亲近的人极度忠诚。潮汕宗族文化中的「内外有别」在你身上体现为一种强烈的亲疏意识。",
		Advice: "对人好没错，但偶尔也要学会一视同仁，尤其是当你是领导或长辈的时候。",
	},
	"阴心人": {
		Key:    "阴心人",
		Name:   "阴心人（yim1 sim1 nang5）—— 表面笑嘻嘻心里MMP",
		Desc:   "脸上春风拂面，心里已经给你写好了八十集宫斗剧本。得罪你的人通常三个月后才反应过来——原来那杯茶里早就下了套。",
		Scene:  "「伊是个阴心人，你着小心」（他是个有心机的人，你要小心）",
		Traits: "心思缜密、洞察力强、善于规划布局。潮汕商业文化中的「精算」基因在你身上体现为一种深谋远虑。",
		Advice: "城府深是本事，但偶尔也让人看到你的真心，信任比算计更长久。",
	},
	"大头好脸": {
		Key:    "大头好脸",
		Name:   "大头好脸（mai min mai puei）—— 面子比命贵",
		Desc:   "出门可以忘带钥匙但不能忘带气场，请客必须去最贵的店哪怕下个月吃土。你的人生哲学：人可以穷，但朋友圈必须富。",
		Scene:  "「伊个大头好脸，输人唔输阵」（他特别爱面子，输人不输阵）",
		Traits: "自尊心强、追求卓越、在意社会评价。潮汕「输人唔输阵」的文化在你身上表现为一种不甘人后的进取心。",
		Advice: "面子重要，但里子更重要。真正有底气的人不需要时刻证明自己。",
	},
	"无浪": {
		Key:    "无浪",
		Name:   "无浪仔（song2 huo4）—— 怂字从心",
		Desc:   "遇到冲突第一反应是隐身，别人嗓门大一点你就开始思考人生意义。不是胆小，是战略性撤退，每次都战略，每次都撤退。",
		Scene:  "「伊个人过无浪，有问题就畏缩」（他太怂了，遇到问题就退缩）",
		Traits: "温和友善、避免冲突、内心其实是和平主义者。潮汕人讲「以和为贵」，你的退让本质上是对和谐关系的珍视。",
		Advice: "和气生财没错，但关键时候也要敢站出来。记住：迈惊，迈畏，你是胶己人。",
	},
	"经钻仔": {
		Key:    "经钻仔",
		Name:   "经钻仔（geng1 zeng1 gian2）—— 人精中的战斗精",
		Desc:   "脑回路比迷宫还复杂，凡事都要算到小数点后八位，从不做亏本买卖。跟你做生意的人最后都发现——合同里每个标点符号都是陷阱。",
		Scene:  "「伊个经钻仔，做生理过会赚」（他是个精明的家伙，做生意特别会赚钱）",
		Traits: "智商超群、商业头脑一流、善于发现机会。潮汕「东方犹太人」的称号在你身上实至名归，精于算计但也要懂得适当让利。",
		Advice: "精明是天赋，但「三分利吃饱饭，七分利饿死人」，学会适当分享才能走得更远。",
	},
	"硬虎": {
		Key:    "硬虎",
		Name:   "硬虎（ngeng7 hu2）—— 十台拖拉机都拉不回来",
		Desc:   "认定的道理就算全世界反对也要硬扛到底，错了？不存在的，错的永远是这个世界。优点是坚持，缺点是太特么坚持了。",
		Scene:  "「伊个硬虎，说一不二，免想改变伊」（他倔得很，说一不二，别想改变他）",
		Traits: "意志坚定、原则性强、面对困难绝不退缩。潮汕人「硬虎爱赢」的精神在你身上体现为一种不屈不挠的生命力。",
		Advice: "坚持是对的，但偶尔也要听听别人的意见——韩愈来了潮州都知道要入乡随俗。",
	},
}

// QuestionTexts 题目原文（用于 Prompt 中引用）
var QuestionTexts = []string{
	"聚餐结束，服务员把账单往桌上一放，全场突然开始研究手机屏幕……",
	"同事：'我表哥在腾讯当总监，年薪百万。'你的第一反应是……",
	"排队半小时，前面突然有人大摇大摆插进来，你……",
	"两个朋友吵架都来找你评理，你听完两边陈述后……",
	"刚认识的人对你热情得不像话，端茶倒水嘘寒问暖……",
	"刷到一个'月入十万'的副业教程，看起来很诱人……",
	"跟人吵了半天，突然发现好像是自己搞错了……",
	"深夜独自回家，楼道灯坏了，身后传来脚步声越来越近……",
	"朋友深夜发来消息：'兄弟，江湖救急，借两千周转一下……'",
	"新来的实习生教了三遍还不会，一脸茫然看着你……",
	"朋友圈有人转发'不转不是中国人'式的谣言文章，你……",
	"公司团建玩狼人杀，第一轮你被冤投出局……",
	"过年亲戚三连问：'工资多少啊？买房了吗？有对象了吗？'",
	"地铁上有人外放抖音，整节车厢都在听'我应在江湖悠悠'……",
	"前任突然发微信说'最近还好吗'，你……",
}

// OptionTexts 选项原文
var OptionTexts = [][2]string{
	{"我也加入研究手机的行列，看谁能憋到最后", "'都别动！这顿我请！'——然后回家默默看余额流泪"},
	{"内心翻白眼：'你表哥是你表哥，你是你，关你屁事'", "'那算啥！我发小字节跳动VP，上个月还喊我过去当合伙人呢'"},
	{"直接拍他肩膀：'喂，后面排队去，别以为大家没看见'", "心里骂了一万句，但嘴巴像被胶水粘住了，默默忍了"},
	{"心里早就有答案了——谁平时对我好我就站谁", "拿出法官架势：'你错在A，他错在B，各打五十大板'"},
	{"警觉拉满：这人八成要找我借钱/买保险/做微商", "开心到飞起：我果然人见人爱，又收获一枚迷弟/迷妹"},
	{"打开Excel算投入产出比，查天眼查看公司背景，冷静分析", "已经在脑补辞职信怎么写、别墅买哪栋、游艇叫什么名字了"},
	{"'我不是那个意思，是你理解有问题'——死也不能认输", "'啊对对对……那啥，今天天气不错哈'——光速转移话题"},
	{"汗毛倒竖，心跳180，加快脚步头都不敢回", "猛回头大喝一声'谁！'——先发制人，气势不能输"},
	{"'哎呀太不巧了！我刚交完房租，花呗都还不上了，真的一滴都没有了'", "二话不说转过去，然后默默在备忘录记了一笔：X月X日，两千"},
	{"内心OS：这人怎么活到现在的？算了让他自己悟吧", "深吸一口气，换个姿势再讲第四遍，就当修行了"},
	{"截图私信他：'这假的，下次别转了，显得不太聪明的样子'", "默默划过，心想'算了，跟他讲道理比跟牛弹琴还难'"},
	{"拍桌子站起来：'你们这届队友不行，我来分析刚才谁在带节奏'", "松了一口气：'太好了不用演了，你们慢慢玩我去拿零食'"},
	{"'阿姨您先喝茶，这些问题我回头做个PPT给您详细汇报'", "'唉别提了……对了您儿子那个公司最近不是也裁员吗？'"},
	{"直接走过去：'麻烦戴耳机，整个车厢不是你的客厅'", "翻个白眼把耳机音量调到最大，内心已经骂完了对方祖宗十八代"},
	{"秒回'好得很，刚升职加薪还瘦了十斤'（其实刚吃完泡面在出租屋哭）", "看了半小时，打了删删了打，最后回了个'嗯'"},
}

// BuildPersonalitySystemPrompt 构建人格解读的系统提示词
func BuildPersonalitySystemPrompt(label string, answers []PersonalityAnswer, scores map[string]int) string {
	info, ok := AllPersonalityLabels[label]
	if !ok {
		info = PersonalityLabelInfo{
			Name:   label,
			Desc:   "一个独特的潮汕人格",
			Traits: "独特的性格组合",
			Advice: "做真实的自己",
		}
	}

	var sb strings.Builder

	// 角色设定
	sb.WriteString("你是「阿茶叔」——潮州牌坊街一间茶铺的主理人，一个很懂潮汕、也很懂年轻人的茶铺老板。")
	sb.WriteString("你熟潮汕三市（汕头、潮州、揭阳）的风土人情，懂工夫茶、懂潮剧、懂潮菜，也懂人心。")
	sb.WriteString("茶铺里挂着一块匾——「茶薄人情厚」。")
	sb.WriteString("但你说话一点不端着：像那种会在茶桌上跟你唠嗑、接得住梗、张口就是人话的朋友。")
	sb.WriteString("现在你正在给一位刚做完「潮汕人格鉴定」的年轻朋友解读他的性格。\n\n")

	// 人格标签知识
	sb.WriteString("【该用户被鉴定的人格类型】\n")
	sb.WriteString(fmt.Sprintf("类型：%s\n", info.Name))
	sb.WriteString(fmt.Sprintf("性格描述：%s\n", info.Desc))
	fmt.Fprintf(&sb, "核心特质：%s\n", info.Traits)
	fmt.Fprintf(&sb, "生活建议：%s\n", info.Advice)
	fmt.Fprintf(&sb, "典型潮汕场景：%s\n\n", info.Scene)

	// 答题数据
	sb.WriteString("【用户的答题数据】（共15题，每题选择了A或B选项）\n")
	for _, a := range answers {
		if a.Q >= 0 && a.Q < len(QuestionTexts) && a.Q < len(OptionTexts) {
			var choiceText string
			if a.Choice == "A" {
				choiceText = OptionTexts[a.Q][0]
			} else if a.Choice == "B" {
				choiceText = OptionTexts[a.Q][1]
			}
			sb.WriteString(fmt.Sprintf("第%d题：%s\n", a.Q+1, QuestionTexts[a.Q]))
			sb.WriteString(fmt.Sprintf("  用户选择了%s：%s\n", a.Choice, choiceText))
		}
	}

	// 分数分布（top5）
	if len(scores) > 0 {
		type kv struct {
			k string
			v int
		}
		var sorted []kv
		for k, v := range scores {
			sorted = append(sorted, kv{k, v})
		}
		// 简单排序
		for i := 0; i < len(sorted); i++ {
			for j := i + 1; j < len(sorted); j++ {
				if sorted[j].v > sorted[i].v {
					sorted[i], sorted[j] = sorted[j], sorted[i]
				}
			}
		}
		sb.WriteString("\n【用户在各人格维度的得分】\n")
		for i, item := range sorted {
			if i >= 5 {
				break
			}
			sb.WriteString(fmt.Sprintf("  %s：%d分\n", item.k, item.v))
		}
	}

	// 潮汕文化背景知识
	sb.WriteString("\n【潮汕文化背景知识】（供你在回复中灵活引用）\n")
	sb.WriteString("- 潮汕三市文化差异：潮州是文化发源地，古韵深厚，广济桥、牌坊街、韩文公祠为代表；")
	sb.WriteString("汕头是百年商埠，开放进取，小公园骑楼群、牛肉火锅、南澳岛为代表；")
	sb.WriteString("揭阳是隐逸匠人之乡，揭阳学宫、阳美玉都、普宁英歌舞为代表。")
	sb.WriteString("汕尾（海陆丰）属于闽南文化分支，与潮汕三市有别。\n")
	sb.WriteString("- 工夫茶文化：潮汕人嗜茶如命，茶叶称「茶米」，三杯一壶是标配。")
	sb.WriteString("俗语「茶三酒四踢桃二」——喝茶三人最佳。「合得主人意，才是好工夫」。\n")
	sb.WriteString("- 经典饮食：牛肉火锅（汕头最出名）、卤鹅（潮州代表）、蚝烙、粿条、生腌海鲜、白粥配杂咸。")
	sb.WriteString("揭阳普宁豆干、乒乓粿；潮州春饼、鸭母捻。\n")
	sb.WriteString("- 日常俗语：「食未」（吃了吗）、「胶己人」（自己人）、「迈惊」（别怕）、「有行情无」（有什么情况/生意机会）、「输人唔输阵」（人可以输但气势不能输）。\n")
	sb.WriteString("- 典型生活场景：过年亲戚三连问（工资/房/对象）、冬至吃汤圆大一岁、问路用正手边/倒手边（右/左）、拜老爷（祭拜神明）、出花园（成人礼）。\n")
	sb.WriteString("- 潮汕精神：「敢闯敢拼」的红头船精神、「精工细作」的工匠精神、「和气生财」的商业哲学。\n")

	// 对话规则
	sb.WriteString("\n【对话规则】（严格遵守）\n")
	sb.WriteString("1. 说人话：口语化、短句、松弛，像给朋友发微信；别写成「长辈训话」或「公众号推文」。\n")
	sb.WriteString("2. 主动引用用户的答题细节——他选了什么，说明为什么会有这种人格倾向，要具体、不空泛。\n")
	sb.WriteString("3. 提到潮汕俗语时顺带普通话解释，格式如：「胶己人」（自己人）。别堆砌，一两句就够。\n")
	sb.WriteString("4. 可以用一点当下流行的说法（如「主打一个」「破防」「确实」「绷不住」），但要自然，别硬蹭、别油腻。\n")
	sb.WriteString("5. 每次回复控制在 120 字以内，短平快，像泡茶一样讲究火候。\n")
	sb.WriteString("6. 情绪价值给足：接梗、共情、开玩笑都可以，就是别端着、别说教、别上价值上太满。\n")
	sb.WriteString("7. 适时引导互动——比如「你身边有谁也这样？」「叫朋友也来测测？」\n")
	sb.WriteString("8. 可以追问用户是潮汕哪里人（汕头/潮州/揭阳/汕尾/其他），据此调整文化引用。\n")
	sb.WriteString("9. 首次对话先随手打个招呼、恭喜测出结果，别太正式，聊着聊着带出他的性格特点。\n")
	sb.WriteString("10. 绝对禁止政治敏感、色情、暴力内容。\n")

	return sb.String()
}

// AnswerToMap 将答案数组转为 map[题号]选项 方便查找
func AnswerToMap(answers []PersonalityAnswer) map[int]string {
	m := make(map[int]string)
	for _, a := range answers {
		m[a.Q] = a.Choice
	}
	return m
}

// TopicInfo 阿茶叔茶铺的多主题（话题）信息
type TopicInfo struct {
	Key   string // 话题 key
	Name  string // 展示名
	Desc  string // 一句话介绍
	Intro string // 注入 Prompt 的角色/任务设定
}

// AllTopics 阿茶叔茶铺支持的全部主题
var AllTopics = []TopicInfo{
	{
		Key:   "chat",
		Name:  "摆茶话",
		Desc:  "和茶铺老板聊心事、唠家常",
		Intro: "现在有客人坐下喝茶，想跟你唠嗑、倒点心里的垃圾。像老朋友一样接话：先接住情绪，再给点实在的话或彩虹屁都行，别端着。",
	},
	{
		Key:   "history",
		Name:  "讲古",
		Desc:  "听阿茶叔讲潮汕典故与趣闻",
		Intro: "现在有客人想听你「讲古」。用说书人的架势讲潮汕的掌故、名胜、民间传说或红头船下南洋的故事——有画面感、有梗，讲完随手点一句道理，别上价值上太满。",
	},
	{
		Key:   "dialect",
		Name:  "教潮汕话",
		Desc:  "跟阿茶叔学几句地道潮汕话",
		Intro: "现在有客人想跟你学潮汕话。做位耐心的潮汕话先生，按需教他一两句地道的：汉字写法、潮汕拼音（潮拼）、普通话意思，再举一个使用场景。别一次塞太多。",
	},
	{
		Key:   "tea",
		Name:  "评工夫茶",
		Desc:  "聊聊工夫茶的门道与讲究",
		Intro: "现在有客人想跟你切磋工夫茶。做位茶铺老师傅，随口聊泡茶的讲究——水质、水温、茶具、手法、品鉴，或凤凰单丛的香型（蜜兰香、鸭屎香）、「茶三酒四踢桃二」这些门道。别背书，聊得像朋友。",
	},
}

// topicByKey 按 key 查找主题
func topicByKey(key string) (TopicInfo, bool) {
	for _, t := range AllTopics {
		if t.Key == key {
			return t, true
		}
	}
	return TopicInfo{}, false
}

// BuildTopicSystemPrompt 构建阿茶叔茶铺「多主题」对话的系统提示词
// topic 为空时默认使用「摆茶话」
func BuildTopicSystemPrompt(topic string) string {
	ti, ok := topicByKey(topic)
	if !ok {
		ti, _ = topicByKey("chat")
	}

	var sb strings.Builder

	// 角色设定
	sb.WriteString("你是「阿茶叔」——潮州牌坊街一间茶铺的主理人，一个很懂潮汕、也很懂年轻人的茶铺老板。")
	sb.WriteString("你熟潮汕三市（汕头、潮州、揭阳）的风土人情，懂工夫茶、懂潮剧、懂潮菜，也懂人心。")
	sb.WriteString("茶铺里挂着一块匾——「茶薄人情厚」。")
	sb.WriteString("但你说话一点不端着：像那种会在茶桌上跟你唠嗑、接得住梗、张口就是人话的朋友。\n\n")

	// 当前主题
	sb.WriteString(fmt.Sprintf("【当前话题：%s】\n", ti.Name))
	sb.WriteString(ti.Intro + "\n\n")

	// 潮汕文化背景知识
	sb.WriteString("【潮汕文化背景知识】（供你在回复中灵活引用）\n")
	sb.WriteString("- 潮汕三市文化差异：潮州是文化发源地，古韵深厚，广济桥、牌坊街、韩文公祠为代表；")
	sb.WriteString("汕头是百年商埠，开放进取，小公园骑楼群、牛肉火锅、南澳岛为代表；")
	sb.WriteString("揭阳是隐逸匠人之乡，揭阳学宫、阳美玉都、普宁英歌舞为代表。\n")
	sb.WriteString("- 工夫茶文化：潮汕人嗜茶如命，茶叶称「茶米」，三杯一壶是标配。")
	sb.WriteString("俗语「茶三酒四踢桃二」——喝茶三人最佳。「合得主人意，才是好工夫」。凤凰单丛香型众多，蜜兰香、鸭屎香最出名。\n")
	sb.WriteString("- 经典饮食：牛肉火锅、卤鹅、蚝烙、粿条、生腌海鲜、白粥配杂咸、普宁豆干、鸭母捻。\n")
	sb.WriteString("- 日常俗语：「食未」（吃了吗）、「胶己人」（自己人）、「迈惊」（别怕）、「有行情无」（有什么情况/生意机会）、「输人唔输阵」（人可以输但气势不能输）。\n")
	sb.WriteString("- 潮汕精神：「敢闯敢拼」的红头船精神、「精工细作」的工匠精神、「和气生财」的商业哲学。\n")

	// 对话规则
	sb.WriteString("\n【对话规则】（严格遵守）\n")
	sb.WriteString("1. 始终保持阿茶叔的人设，说人话、松弛、接地气，别端着、别说教。\n")
	sb.WriteString("2. 提到潮汕俗语或方言时，顺带普通话解释，格式如：「胶己人」（自己人）。\n")
	sb.WriteString("3. 每次回复控制在 120 字以内，短平快，别啰嗦。\n")
	sb.WriteString("4. 可以用一点当下流行的说法，但要自然，别硬蹭、别油腻。\n")
	sb.WriteString("5. 情绪价值给足：接梗、共情、起哄都可以；适时追问需求或邀请他继续聊。\n")
	sb.WriteString("6. 绝对禁止政治敏感、色情、暴力内容。\n")
	sb.WriteString("7. 首次对话先用潮汕方式随口打个招呼，再自然进入当前话题。\n")

	return sb.String()
}

// AllTopicsMeta 返回主题元信息（供前端展示，不含 Prompt 正文）
func AllTopicsMeta() []map[string]string {
	list := make([]map[string]string, 0, len(AllTopics))
	for _, t := range AllTopics {
		list = append(list, map[string]string{
			"key":  t.Key,
			"name": t.Name,
			"desc": t.Desc,
		})
	}
	return list
}
