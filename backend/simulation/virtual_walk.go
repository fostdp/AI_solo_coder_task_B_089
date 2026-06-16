package simulation

import (
	"math"
	"plankroad-backend/models"
)

// ============================================
// 虚拟漫游路径生成器
// 新增独立文件，不修改原有代码
// ============================================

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

// 各遗址的历史故事点
var siteStoryPoints = map[int][]models.StoryPoint{
	1: { // 明月峡
		{TimeOffset: 5, Title: "明月峡栈道", Content: "这里是秦蜀古道的咽喉，诸葛亮《后出师表》中'剑阁峥嵘而崔嵬'所指之处。脚下的每一根横梁，都承载着秦汉的风霜。"},
		{TimeOffset: 20, Title: "先秦凿孔", Content: "距今2300年前，秦人用'火焚水激'之法，在这坚硬的石灰岩上凿出方孔。烧热岩石，冷水浇淬，利用热胀冷缩使岩石开裂。"},
		{TimeOffset: 40, Title: "千年木梁", Content: "这些木梁选用百年柏木，经火烤防腐处理，插入岩壁1米深。2000年过去，木质依然坚韧。"},
		{TimeOffset: 60, Title: "蜀道难", Content: "李白叹曰：'蜀道之难，难于上青天！'侧身西望长咨嗟。此刻你脚下之路，便是诗中所描绘的天险。"},
	},
	2: { // 石门
		{TimeOffset: 5, Title: "石门十三品", Content: "这里有'汉魏十三品'摩崖石刻，是中国书法艺术的瑰宝。曹操手书'衮雪'二字便在此处。"},
		{TimeOffset: 25, Title: "世界最早的人工隧道", Content: "石门开凿于东汉永平年间（公元63年），是世界上最早的人工通车隧道，长15.8米，高4.4米。"},
	},
	3: { // 子午道
		{TimeOffset: 5, Title: "子午道", Content: "刘邦被封汉王，就是从这里前往南郑。鸿门宴后，张良送刘邦至此，'明修栈道，暗度陈仓'的故事便发生于此。"},
		{TimeOffset: 30, Title: "千里栈道", Content: "子午道长600余里，是连接长安与汉中的要道。沿途悬崖峭壁，工程浩大。"},
	},
	4: { // 褒斜道
		{TimeOffset: 5, Title: "褒斜道", Content: "这条古道沿褒水、斜水河谷而行，全长470余里。始建于战国，是秦蜀之间最重要的交通要道。"},
		{TimeOffset: 30, Title: "诸葛亮造木牛流马", Content: "相传诸葛亮北伐时，在此处造'木牛流马'运送粮草，解决了蜀道运输的难题。"},
	},
	5: { // 陈仓道
		{TimeOffset: 5, Title: "暗度陈仓", Content: "公元前206年，韩信'明修栈道，暗度陈仓'，派樊哙假意修复褒斜道，大军却从陈仓道迂回，一举平定三秦。"},
		{TimeOffset: 30, Title: "故道", Content: "陈仓道又称'故道'，是最古老的蜀道之一。道路相对平缓，但绕行较远。"},
	},
	6: { // 金牛道
		{TimeOffset: 5, Title: "金牛道", Content: "相传秦惠文王欲伐蜀，造五头石牛，言能便金。蜀王信之，命五丁力士开道迎牛，秦军随之而入，蜀国遂灭。"},
		{TimeOffset: 30, Title: "剑门关", Content: "金牛道上的剑门关，'一夫当关，万夫莫开'。诸葛亮在此建关戍守，姜维拒钟会十万大军于此。"},
	},
	7: { // 米仓道
		{TimeOffset: 5, Title: "米仓道", Content: "穿越米仓山的古道，因山多产米而得名。是连接汉中与巴蜀的重要通道。"},
		{TimeOffset: 30, Title: "荔枝道", Content: "旁边的荔枝道，是唐玄宗为杨贵妃送荔枝的专用道。'一骑红尘妃子笑，无人知是荔枝来'。"},
	},
	8: { // 傥骆道
		{TimeOffset: 5, Title: "傥骆道", Content: "傥骆道是蜀道中最险峻的一条，全长420里，翻越秦岭主脉。三国时魏蜀交兵多经此道。"},
		{TimeOffset: 30, Title: "刘禅投降之路", Content: "公元263年，魏将邓艾偷渡阴平，诸葛亮之子诸葛瞻战死绵竹，刘禅就是从这条古道投降，蜀汉灭亡。"},
	},
	9: { // 荔枝道
		{TimeOffset: 5, Title: "荔枝道", Content: "这条古道专为杨贵妃运送新鲜荔枝而设。从四川涪陵到长安，快马换骑，日夜兼程，三日可达。"},
		{TimeOffset: 30, Title: "红尘一骑", Content: "杜牧诗云：'长安回望绣成堆，山顶千门次第开。一骑红尘妃子笑，无人知是荔枝来。'"},
	},
	10: { // 阴平道
		{TimeOffset: 5, Title: "阴平道", Content: "这是最险峻的蜀道，邓艾由此偷渡灭蜀。'自阴平道无人之地七百余里，凿山通道，造作桥阁。'"},
		{TimeOffset: 30, Title: "邓艾偷渡", Content: "公元263年，邓艾率万人从阴平道进军，以毡自裹，推转而下，奇袭成都，刘禅出降，蜀汉灭亡。"},
	},
}

// 生成虚拟漫游路径
func GenerateVirtualWalkPath(site *models.PlankroadSite, customConfig ...WalkPathConfig) *models.VirtualWalkPath {
	cfg := DefaultWalkConfig
	if len(customConfig) > 0 {
		cfg = customConfig[0]
	}

	// 获取栈道配置
	plankType := getSitePlankType(site)
	plankCfg := BuildPlankTypeConfig(site, plankType)

	// 生成路径点
	waypoints := generateWaypoints(site, plankCfg, cfg)

	// 计算总长度和时间
	totalLength := 0.0
	for i := 1; i < len(waypoints); i++ {
		dx := waypoints[i].X - waypoints[i-1].X
		dy := waypoints[i].Y - waypoints[i-1].Y
		dz := waypoints[i].Z - waypoints[i-1].Z
		totalLength += math.Sqrt(dx*dx + dy*dy + dz*dz)
	}

	// 估算时间：基于路径点间实际距离和速度
	totalTime := cfg.StartDelay
	for i := 1; i < len(waypoints); i++ {
		wp := waypoints[i]
		prevWP := waypoints[i-1]

		speed := cfg.NormalSpeed
		if wp.IsNarrow {
			speed = cfg.NarrowPathSpeed
		}
		if wp.MoveSpeed > 0 {
			speed = wp.MoveSpeed
		}
		if speed < 0.1 {
			speed = 0.1
		}

		// 相邻路径点间实际距离
		dx := wp.X - prevWP.X
		dy := wp.Y - prevWP.Y
		dz := wp.Z - prevWP.Z
		dist := math.Sqrt(dx*dx + dy*dy + dz*dz)

		totalTime += dist / speed
	}

	// 获取故事点
	storyPoints := siteStoryPoints[site.SiteID]
	if storyPoints == nil {
		storyPoints = []models.StoryPoint{
			{TimeOffset: 5, Title: site.SiteName, Content: "这是" + site.ConstructionEra + "修建的古栈道，距今已有2000多年历史。"},
			{TimeOffset: 30, Title: "工程奇迹", Content: "在没有现代机械的古代，先民们仅凭双手和简单工具，在这陡峭的悬崖上修建了这一伟大工程。"},
		}
	}

	return &models.VirtualWalkPath{
		SiteID:      site.SiteID,
		Waypoints:   waypoints,
		Duration:    totalTime,
		Length:      totalLength,
		HasAudio:    false,
		StoryPoints: storyPoints,
	}
}

// 平滑插值
func lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}

// 限制相邻点视角变化率
func clampAngleChange(prevLook, currLook, maxChange float64) float64 {
	diff := currLook - prevLook
	if math.Abs(diff) > maxChange {
		return prevLook + math.Copysign(maxChange, diff)
	}
	return currLook
}

// 生成路径点（含防眩晕平滑）
func generateWaypoints(site *models.PlankroadSite, plankCfg PlankTypeConfig, cfg WalkPathConfig) []models.Waypoint {
	var waypoints []models.Waypoint

	beamCount := min(site.BeamCount, 50)
	beamLength := plankCfg.BeamLength
	stepLength := 0.5 // 每步约0.5m，防止画面跳跃
	totalLength := float64(beamCount) * stepLength

	// 起始点（稍远，引入场景）
	startX := -10.0
	startY := plankCfg.PillarHeight + 1.6 // 人眼高度约1.6m
	startZ := -beamLength - 2.0

	waypoints = append(waypoints, models.Waypoint{
		X: startX, Y: startY, Z: startZ,
		LookAtX: 0, LookAtY: startY, LookAtZ: 0,
		FOV:       cfg.FOV,
		MoveSpeed: cfg.NormalSpeed * 0.5, // 开始慢速
		HeightAboveGround: plankCfg.PillarHeight + 5.0,
	})

	// 沿栈道生成路径点（更密集，每0.25m一个点）
	numSteps := int(totalLength / 0.25)
	if numSteps < beamCount*2 {
		numSteps = beamCount * 2
	}
	_ = plankCfg.CliffAngle * math.Pi / 180.0

	// 前一帧状态用于平滑
	prevY := startY
	prevLookAtX := 0.0
	prevLookAtY := startY
	prevLookAtZ := 0.0
	prevSpeed := cfg.NormalSpeed * 0.5

	for i := 0; i < numSteps; i++ {
		progress := float64(i) / float64(numSteps-1)

		// 沿栈道X方向前进
		x := -8.0 + progress * totalLength

		// Z方向位置：根据栈道类型调整
		var baseZ float64
		switch plankCfg.Type {
		case models.PlankTypeNoPillar:
			baseZ = -beamLength * 0.8
		case models.PlankTypeCliffHugging:
			baseZ = -0.3
		default:
			baseZ = -beamLength * 0.5
		}

		// 横向偏移（防眩晕模式下减小幅度）
		edgeAmp := 0.1
		if cfg.AntiMotionSickness {
			edgeAmp = 0.03
		}
		edgeOffset := math.Sin(progress*math.Pi*3) * edgeAmp

		// 高度变化（防眩晕模式下减小幅度）
		elevAmp := 0.3
		if cfg.AntiMotionSickness {
			elevAmp = cfg.MaxHeightChange
		}
		elevationOffset := math.Sin(progress*math.Pi*2) * elevAmp
		y := plankCfg.PillarHeight + 1.6 + elevationOffset

		// 高度变化平滑：限制相邻点高度差
		if cfg.AntiMotionSickness {
			maxDeltaY := cfg.MaxHeightChange * 0.25
			if math.Abs(y-prevY) > maxDeltaY {
				y = prevY + math.Copysign(maxDeltaY, y-prevY)
			}
		}

		// 朝向：向前看为主（防眩晕模式下减少向下和侧面看）
		lookAheadX := x + 5.0
		lookAheadY := y - 0.1
		if cfg.AntiMotionSickness {
			lookAheadY = y - 0.15 // 防眩晕模式下略微向下看但不要太大
		} else {
			lookAheadY = y - 0.3
		}
		lookAheadZ := baseZ

		// 特殊观景逻辑（防眩晕模式下减少频繁视角切换）
		isSpecialView := false
		if !cfg.AntiMotionSickness {
			if (i+3)%40 == 0 {
				lookAheadY = y - 1.0
				isSpecialView = true
			}
			if (i+5)%60 == 0 {
				lookAheadX = x + 15
				lookAheadY = y + 3
				lookAheadZ = -beamLength - 5
				isSpecialView = true
			}
		}

		// 视角平滑（防眩晕模式）
		if cfg.AntiMotionSickness {
			maxLookChange := cfg.MaxLookAngleChange * 0.25
			lookAheadX = clampAngleChange(prevLookAtX, lookAheadX, maxLookChange*5.0)
			lookAheadY = clampAngleChange(prevLookAtY, lookAheadY, maxLookChange)
			lookAheadZ = clampAngleChange(prevLookAtZ, lookAheadZ, maxLookChange*2.0)
		}

		// 判断是否为窄道
		isNarrow := false
		if plankCfg.Type == models.PlankTypeCliffHugging {
			isNarrow = true
		} else if plankCfg.Type == models.PlankTypeNoPillar && !cfg.AntiMotionSickness {
			isNarrow = i%20 == 0
		}

		// 速度平滑过渡
		targetSpeed := cfg.NormalSpeed
		if isNarrow {
			targetSpeed = cfg.NarrowPathSpeed
		}
		if isSpecialView {
			targetSpeed = cfg.NormalSpeed * 0.6
		}
		currentSpeed := targetSpeed
		if cfg.AntiMotionSickness {
			// 速度指数平滑
			currentSpeed = lerp(prevSpeed, targetSpeed, 0.3)
		}

		// 计算距地面高度
		heightAboveGround := plankCfg.PillarHeight + 5.0 + math.Sin(progress*math.Pi)*1.5
		if plankCfg.PillarHeight > 0 {
			heightAboveGround = plankCfg.PillarHeight + 2.0
		}

		// FOV：防眩晕模式下不动态调整
		fov := cfg.FOV
		if isNarrow && !cfg.AntiMotionSickness {
			fov = cfg.FOV + 3
		}

		wp := models.Waypoint{
			X:                 x,
			Y:                 y,
			Z:                 baseZ + edgeOffset,
			LookAtX:           lookAheadX,
			LookAtY:           lookAheadY,
			LookAtZ:           lookAheadZ,
			FOV:               fov,
			MoveSpeed:         currentSpeed,
			IsNarrow:          isNarrow,
			HeightAboveGround: heightAboveGround,
		}

		waypoints = append(waypoints, wp)

		// 记录前一帧状态
		prevY = y
		prevLookAtX = lookAheadX
		prevLookAtY = lookAheadY
		prevLookAtZ = lookAheadZ
		prevSpeed = currentSpeed
	}

	// 结束点
	lastWP := waypoints[len(waypoints)-1]
	waypoints = append(waypoints, models.Waypoint{
		X:                 lastWP.X + 2,
		Y:                 lastWP.Y,
		Z:                 lastWP.Z,
		LookAtX:           lastWP.X + 15,
		LookAtY:           lastWP.Y,
		LookAtZ:           lastWP.Z,
		FOV:               cfg.FOV,
		MoveSpeed:         cfg.NormalSpeed,
		HeightAboveGround: lastWP.HeightAboveGround,
	})

	return waypoints
}

// 生成第一人称视角效果参数（供前端使用）
func GetFirstPersonEffects(plankType string) map[string]interface{} {
	effects := make(map[string]interface{})

	// 防眩晕基础参数
	effects["anti_motion_sickness"] = true
	effects["camera_smoothing"] = 0.85
	effects["max_look_angle_change_per_sec"] = 30.0 // 度/秒
	effects["fov_locked"] = true                     // FOV锁定不动态变化

	switch plankType {
	case models.PlankTypeNoPillar:
		effects["headBobAmp"] = 0.04   // 防眩晕：减半头部晃动
		effects["cameraShake"] = 0.005 // 防眩晕：大幅减小震动
		effects["breathingRate"] = 1.1 // 防眩晕：呼吸频率略增
		effects["depthOfField"] = false // 防眩晕：关闭景深
		effects["vignette"] = 0.05     // 防眩晕：减小暗角
		effects["description"] = "无柱栈道，脚下便是深渊，请小心行走（防眩晕模式已开启）"
	case models.PlankTypeCliffHugging:
		effects["headBobAmp"] = 0.03
		effects["cameraShake"] = 0.003
		effects["breathingRate"] = 1.15
		effects["depthOfField"] = false
		effects["vignette"] = 0.08
		effects["description"] = "依崖窄道，贴壁而行，一侧是千仞绝壁（防眩晕模式已开启）"
	default:
		effects["headBobAmp"] = 0.02
		effects["cameraShake"] = 0.002
		effects["breathingRate"] = 1.0
		effects["depthOfField"] = false
		effects["vignette"] = 0.03
		effects["description"] = "标准栈道，虽有立柱支撑，但仍需谨慎前行（防眩晕模式已开启）"
	}

	return effects
}

// 获取惊险程度评估
func GetAdventureLevel(site *models.PlankroadSite) int {
	plankType := getSitePlankType(site)
	elevation := site.Elevation

	baseLevel := 3 // 基础惊险度

	// 根据栈道类型调整
	switch plankType {
	case models.PlankTypeNoPillar:
		baseLevel += 3
	case models.PlankTypeCliffHugging:
		baseLevel += 4
	}

	// 根据海拔调整
	if elevation > 1500 {
		baseLevel += 1
	}
	if elevation > 2500 {
		baseLevel += 1
	}

	// 根据梁数（长度）调整
	if site.BeamCount > 100 {
		baseLevel += 1
	}

	if baseLevel > 10 {
		baseLevel = 10
	}

	return baseLevel
}
