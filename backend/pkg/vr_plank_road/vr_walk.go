package vr_plank_road

import (
	"math"

	"plankroad-backend/models"
	"plankroad-backend/pkg/form_comparator"
)

// getSitePlankType 获取遗址栈道类型
func getSitePlankType(site *models.PlankroadSite) string {
	if site.PlankType != "" {
		return site.PlankType
	}
	return models.PlankTypeStandard
}

// GetDefaultWalkConfig 获取默认漫游配置
func GetDefaultWalkConfig() WalkPathConfig {
	return DefaultWalkConfig
}

// GetStoryPoints 获取指定遗址的历史故事点
func GetStoryPoints(siteID int) []models.StoryPoint {
	if points, ok := siteStoryPoints[siteID]; ok {
		return points
	}
	return nil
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

// GenerateVirtualWalkPath 生成虚拟漫游路径
func GenerateVirtualWalkPath(site *models.PlankroadSite, customConfig ...WalkPathConfig) *models.VirtualWalkPath {
	cfg := DefaultWalkConfig
	if len(customConfig) > 0 {
		cfg = customConfig[0]
	}

	plankType := getSitePlankType(site)
	plankCfg := form_comparator.BuildPlankTypeConfig(site, plankType)

	waypoints := generateWaypoints(site, plankCfg, cfg)

	totalLength := 0.0
	for i := 1; i < len(waypoints); i++ {
		dx := waypoints[i].X - waypoints[i-1].X
		dy := waypoints[i].Y - waypoints[i-1].Y
		dz := waypoints[i].Z - waypoints[i-1].Z
		totalLength += math.Sqrt(dx*dx + dy*dy + dz*dz)
	}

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

		dx := wp.X - prevWP.X
		dy := wp.Y - prevWP.Y
		dz := wp.Z - prevWP.Z
		dist := math.Sqrt(dx*dx + dy*dy + dz*dz)

		totalTime += dist / speed
	}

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

// 生成路径点（含防眩晕平滑）
func generateWaypoints(site *models.PlankroadSite, plankCfg form_comparator.PlankTypeConfig, cfg WalkPathConfig) []models.Waypoint {
	var waypoints []models.Waypoint

	beamCount := min(site.BeamCount, 50)
	beamLength := plankCfg.BeamLength
	stepLength := 0.5
	totalLength := float64(beamCount) * stepLength

	startX := -10.0
	startY := plankCfg.PillarHeight + 1.6
	startZ := -beamLength - 2.0

	waypoints = append(waypoints, models.Waypoint{
		X: startX, Y: startY, Z: startZ,
		LookAtX: 0, LookAtY: startY, LookAtZ: 0,
		FOV:       cfg.FOV,
		MoveSpeed: cfg.NormalSpeed * 0.5,
		HeightAboveGround: plankCfg.PillarHeight + 5.0,
	})

	numSteps := int(totalLength / 0.25)
	if numSteps < beamCount*2 {
		numSteps = beamCount * 2
	}
	_ = plankCfg.CliffAngle * math.Pi / 180.0

	prevY := startY
	prevLookAtX := 0.0
	prevLookAtY := startY
	prevLookAtZ := 0.0
	prevSpeed := cfg.NormalSpeed * 0.5

	for i := 0; i < numSteps; i++ {
		progress := float64(i) / float64(numSteps-1)

		x := -8.0 + progress * totalLength

		var baseZ float64
		switch plankCfg.Type {
		case models.PlankTypeNoPillar:
			baseZ = -beamLength * 0.8
		case models.PlankTypeCliffHugging:
			baseZ = -0.3
		default:
			baseZ = -beamLength * 0.5
		}

		edgeAmp := 0.1
		if cfg.AntiMotionSickness {
			edgeAmp = 0.03
		}
		edgeOffset := math.Sin(progress*math.Pi*3) * edgeAmp

		elevAmp := 0.3
		if cfg.AntiMotionSickness {
			elevAmp = cfg.MaxHeightChange
		}
		elevationOffset := math.Sin(progress*math.Pi*2) * elevAmp
		y := plankCfg.PillarHeight + 1.6 + elevationOffset

		if cfg.AntiMotionSickness {
			maxDeltaY := cfg.MaxHeightChange * 0.25
			if math.Abs(y-prevY) > maxDeltaY {
				y = prevY + math.Copysign(maxDeltaY, y-prevY)
			}
		}

		lookAheadX := x + 5.0
		lookAheadY := y - 0.1
		if cfg.AntiMotionSickness {
			lookAheadY = y - 0.15
		} else {
			lookAheadY = y - 0.3
		}
		lookAheadZ := baseZ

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

		if cfg.AntiMotionSickness {
			maxLookChange := cfg.MaxLookAngleChange * 0.25
			lookAheadX = clampAngleChange(prevLookAtX, lookAheadX, maxLookChange*5.0)
			lookAheadY = clampAngleChange(prevLookAtY, lookAheadY, maxLookChange)
			lookAheadZ = clampAngleChange(prevLookAtZ, lookAheadZ, maxLookChange*2.0)
		}

		isNarrow := false
		if plankCfg.Type == models.PlankTypeCliffHugging {
			isNarrow = true
		} else if plankCfg.Type == models.PlankTypeNoPillar && !cfg.AntiMotionSickness {
			isNarrow = i%20 == 0
		}

		targetSpeed := cfg.NormalSpeed
		if isNarrow {
			targetSpeed = cfg.NarrowPathSpeed
		}
		if isSpecialView {
			targetSpeed = cfg.NormalSpeed * 0.6
		}
		currentSpeed := targetSpeed
		if cfg.AntiMotionSickness {
			currentSpeed = lerp(prevSpeed, targetSpeed, 0.3)
		}

		heightAboveGround := plankCfg.PillarHeight + 5.0 + math.Sin(progress*math.Pi)*1.5
		if plankCfg.PillarHeight > 0 {
			heightAboveGround = plankCfg.PillarHeight + 2.0
		}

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

		prevY = y
		prevLookAtX = lookAheadX
		prevLookAtY = lookAheadY
		prevLookAtZ = lookAheadZ
		prevSpeed = currentSpeed
	}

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

// GetFirstPersonEffects 生成第一人称视角效果参数（供前端使用）
func GetFirstPersonEffects(plankType string) map[string]interface{} {
	effects := make(map[string]interface{})

	effects["anti_motion_sickness"] = true
	effects["camera_smoothing"] = 0.85
	effects["max_look_angle_change_per_sec"] = 30.0
	effects["fov_locked"] = true

	switch plankType {
	case models.PlankTypeNoPillar:
		effects["headBobAmp"] = 0.04
		effects["cameraShake"] = 0.005
		effects["breathingRate"] = 1.1
		effects["depthOfField"] = false
		effects["vignette"] = 0.05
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

// GetAdventureLevel 获取惊险程度评估
func GetAdventureLevel(site *models.PlankroadSite) int {
	plankType := getSitePlankType(site)
	elevation := site.Elevation

	baseLevel := 3

	switch plankType {
	case models.PlankTypeNoPillar:
		baseLevel += 3
	case models.PlankTypeCliffHugging:
		baseLevel += 4
	}

	if elevation > 1500 {
		baseLevel += 1
	}
	if elevation > 2500 {
		baseLevel += 1
	}

	if site.BeamCount > 100 {
		baseLevel += 1
	}

	if baseLevel > 10 {
		baseLevel = 10
	}

	return baseLevel
}

// CalculateWalkMetrics 计算漫游指标
func CalculateWalkMetrics(path *models.VirtualWalkPath) WalkMetrics {
	if path == nil || len(path.Waypoints) < 2 {
		return WalkMetrics{}
	}

	totalDistance := 0.0
	maxHeight := path.Waypoints[0].Y
	minHeight := path.Waypoints[0].Y
	maxViewAngleChange := 0.0

	for i := 1; i < len(path.Waypoints); i++ {
		wp := path.Waypoints[i]
		prevWP := path.Waypoints[i-1]

		dx := wp.X - prevWP.X
		dy := wp.Y - prevWP.Y
		dz := wp.Z - prevWP.Z
		dist := math.Sqrt(dx*dx + dy*dy + dz*dz)
		totalDistance += dist

		if wp.Y > maxHeight {
			maxHeight = wp.Y
		}
		if wp.Y < minHeight {
			minHeight = wp.Y
		}

		speed := wp.MoveSpeed
		if speed <= 0 {
			speed = 1.0
		}
		timeStep := dist / speed

		lookDx := wp.LookAtX - prevWP.LookAtX
		lookDy := wp.LookAtY - prevWP.LookAtY
		lookDz := wp.LookAtZ - prevWP.LookAtZ
		lookDist := math.Sqrt(lookDx*lookDx + lookDy*lookDy + lookDz*lookDz)

		if timeStep > 0 {
			angleChange := (lookDist / timeStep) * (180.0 / math.Pi)
			if angleChange > maxViewAngleChange {
				maxViewAngleChange = angleChange
			}
		}
	}

	avgSpeed := 0.0
	if path.Duration > 0 {
		avgSpeed = totalDistance / path.Duration
	}

	return WalkMetrics{
		TotalDistance:      totalDistance,
		TotalDuration:      path.Duration,
		AverageSpeed:       avgSpeed,
		MaxHeight:          maxHeight,
		MinHeight:          minHeight,
		MaxViewAngleChange: maxViewAngleChange,
		ElevationRange:     maxHeight - minHeight,
	}
}
