package vr_plank_road

import "plankroad-backend/models"

// WalkPathConfig 虚拟漫游路径配置
type WalkPathConfig struct {
	MoveSpeed          float64 // 移动速度 m/s
	LookSpeed          float64 // 视角旋转速度
	NarrowPathSpeed    float64 // 窄道慢速
	NormalSpeed        float64 // 正常速度
	StartDelay         float64 // 开始延迟
	FOV                float64 // 视野角度
	NarrowThreshold    float64 // 栈道宽度小于此值为窄道
	AntiMotionSickness bool    // 防眩晕模式：开启后平滑视角、速度和高度变化
	CameraSmoothing    float64 // 相机平滑系数 0-1，越大越平滑
	MaxHeightChange    float64 // 每米最大高度变化 m，防止突然升降
	MaxLookAngleChange float64 // 每帧最大视角变化（度）
}

// DefaultWalkConfig 默认漫游配置
var DefaultWalkConfig = WalkPathConfig{
	MoveSpeed:          1.5,
	LookSpeed:          0.5,
	NarrowPathSpeed:    0.8,
	NormalSpeed:        1.5,
	StartDelay:         2.0,
	FOV:                75,
	NarrowThreshold:    1.2,
	AntiMotionSickness: true,
	CameraSmoothing:    0.85,
	MaxHeightChange:    0.15,
	MaxLookAngleChange: 15.0,
}

// CameraState 相机状态
type CameraState struct {
	PositionX float64 // 相机位置X
	PositionY float64 // 相机位置Y
	PositionZ float64 // 相机位置Z
	LookAtX   float64 // 朝向点X
	LookAtY   float64 // 朝向点Y
	LookAtZ   float64 // 朝向点Z
	FOV       float64 // 视野角度
}

// MotionSicknessParams 防眩晕参数
type MotionSicknessParams struct {
	AntiMotionSickness      bool    // 是否开启防眩晕模式
	CameraSmoothing         float64 // 相机平滑系数 0-1
	MaxHeightChangePerMeter float64 // 每米最大高度变化 m
	MaxLookAngleChange      float64 // 每帧最大视角变化（度）
	HeadBobAmplitude        float64 // 头部晃动幅度
	CameraShakeLevel        float64 // 相机震动级别
	BreathingRate           float64 // 呼吸频率
	DepthOfFieldEnabled     bool    // 是否开启景深
	VignetteStrength        float64 // 暗角强度
}

// WalkMetrics 漫游指标
type WalkMetrics struct {
	TotalDistance        float64 // 总距离（米）
	TotalDuration        float64 // 总时长（秒）
	AverageSpeed         float64 // 平均速度（m/s）
	MaxHeight            float64 // 最大高度
	MinHeight            float64 // 最小高度
	MaxViewAngleChange   float64 // 最大视角变化率（度/秒）
	ElevationRange       float64 // 海拔变化范围
}

// MaterialProps 材料属性
type MaterialProps struct {
	ElasticModulus   float64
	PoissonRatio     float64
	Density          float64
	Alpha            float64
	AllowStress      float64
	ContactStiffness float64
	FrictionCoeff    float64
}

// 各遗址的历史故事点
var siteStoryPoints = map[int][]models.StoryPoint{
	1: {
		{TimeOffset: 5, Title: "明月峡栈道", Content: "这里是秦蜀古道的咽喉，诸葛亮《后出师表》中'剑阁峥嵘而崔嵬'所指之处。脚下的每一根横梁，都承载着秦汉的风霜。"},
		{TimeOffset: 20, Title: "先秦凿孔", Content: "距今2300年前，秦人用'火焚水激'之法，在这坚硬的石灰岩上凿出方孔。烧热岩石，冷水浇淬，利用热胀冷缩使岩石开裂。"},
		{TimeOffset: 40, Title: "千年木梁", Content: "这些木梁选用百年柏木，经火烤防腐处理，插入岩壁1米深。2000年过去，木质依然坚韧。"},
		{TimeOffset: 60, Title: "蜀道难", Content: "李白叹曰：'蜀道之难，难于上青天！'侧身西望长咨嗟。此刻你脚下之路，便是诗中所描绘的天险。"},
	},
	2: {
		{TimeOffset: 5, Title: "石门十三品", Content: "这里有'汉魏十三品'摩崖石刻，是中国书法艺术的瑰宝。曹操手书'衮雪'二字便在此处。"},
		{TimeOffset: 25, Title: "世界最早的人工隧道", Content: "石门开凿于东汉永平年间（公元63年），是世界上最早的人工通车隧道，长15.8米，高4.4米。"},
	},
	3: {
		{TimeOffset: 5, Title: "子午道", Content: "刘邦被封汉王，就是从这里前往南郑。鸿门宴后，张良送刘邦至此，'明修栈道，暗度陈仓'的故事便发生于此。"},
		{TimeOffset: 30, Title: "千里栈道", Content: "子午道长600余里，是连接长安与汉中的要道。沿途悬崖峭壁，工程浩大。"},
	},
	4: {
		{TimeOffset: 5, Title: "褒斜道", Content: "这条古道沿褒水、斜水河谷而行，全长470余里。始建于战国，是秦蜀之间最重要的交通要道。"},
		{TimeOffset: 30, Title: "诸葛亮造木牛流马", Content: "相传诸葛亮北伐时，在此处造'木牛流马'运送粮草，解决了蜀道运输的难题。"},
	},
	5: {
		{TimeOffset: 5, Title: "暗度陈仓", Content: "公元前206年，韩信'明修栈道，暗度陈仓'，派樊哙假意修复褒斜道，大军却从陈仓道迂回，一举平定三秦。"},
		{TimeOffset: 30, Title: "故道", Content: "陈仓道又称'故道'，是最古老的蜀道之一。道路相对平缓，但绕行较远。"},
	},
	6: {
		{TimeOffset: 5, Title: "金牛道", Content: "相传秦惠文王欲伐蜀，造五头石牛，言能便金。蜀王信之，命五丁力士开道迎牛，秦军随之而入，蜀国遂灭。"},
		{TimeOffset: 30, Title: "剑门关", Content: "金牛道上的剑门关，'一夫当关，万夫莫开'。诸葛亮在此建关戍守，姜维拒钟会十万大军于此。"},
	},
	7: {
		{TimeOffset: 5, Title: "米仓道", Content: "穿越米仓山的古道，因山多产米而得名。是连接汉中与巴蜀的重要通道。"},
		{TimeOffset: 30, Title: "荔枝道", Content: "旁边的荔枝道，是唐玄宗为杨贵妃送荔枝的专用道。'一骑红尘妃子笑，无人知是荔枝来'。"},
	},
	8: {
		{TimeOffset: 5, Title: "傥骆道", Content: "傥骆道是蜀道中最险峻的一条，全长420里，翻越秦岭主脉。三国时魏蜀交兵多经此道。"},
		{TimeOffset: 30, Title: "刘禅投降之路", Content: "公元263年，魏将邓艾偷渡阴平，诸葛亮之子诸葛瞻战死绵竹，刘禅就是从这条古道投降，蜀汉灭亡。"},
	},
	9: {
		{TimeOffset: 5, Title: "荔枝道", Content: "这条古道专为杨贵妃运送新鲜荔枝而设。从四川涪陵到长安，快马换骑，日夜兼程，三日可达。"},
		{TimeOffset: 30, Title: "红尘一骑", Content: "杜牧诗云：'长安回望绣成堆，山顶千门次第开。一骑红尘妃子笑，无人知是荔枝来。'"},
	},
	10: {
		{TimeOffset: 5, Title: "阴平道", Content: "这是最险峻的蜀道，邓艾由此偷渡灭蜀。'自阴平道无人之地七百余里，凿山通道，造作桥阁。'"},
		{TimeOffset: 30, Title: "邓艾偷渡", Content: "公元263年，邓艾率万人从阴平道进军，以毡自裹，推转而下，奇袭成都，刘禅出降，蜀汉灭亡。"},
	},
}
