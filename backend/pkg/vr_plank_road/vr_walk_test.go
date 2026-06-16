package vr_plank_road

import (
	"math"
	"testing"

	"plankroad-backend/models"
	"plankroad-backend/pkg/form_comparator"
)

func createTestSite(siteID int, plankType string, beamCount int, elevation float64) *models.PlankroadSite {
	return &models.PlankroadSite{
		SiteID:          siteID,
		SiteName:        "测试栈道",
		Region:          "测试地区",
		Elevation:       elevation,
		ConstructionEra: "秦朝",
		TotalLength:     100.0,
		BeamCount:       beamCount,
		RockType:        "石灰岩",
		WoodType:        "柏木",
		PlankType:       plankType,
		HasPillar:       plankType == models.PlankTypeStandard,
		CliffAngle:      90.0,
		BeamInsertDepth: 1.0,
	}
}

func TestGenerateVirtualWalkPath(t *testing.T) {
	site := createTestSite(1, models.PlankTypeStandard, 30, 1000.0)

	t.Run("默认配置", func(t *testing.T) {
		path := GenerateVirtualWalkPath(site)
		if path == nil {
			t.Fatalf("GenerateVirtualWalkPath 返回 nil")
		}
		if path.SiteID != site.SiteID {
			t.Errorf("SiteID 不匹配: 期望 %d, 实际 %d", site.SiteID, path.SiteID)
		}
		if len(path.Waypoints) < 10 {
			t.Errorf("路径点数量不足: 期望至少 10 个, 实际 %d", len(path.Waypoints))
		}
		if path.Length <= 0 {
			t.Errorf("路径长度应为正数, 实际 %f", path.Length)
		}
		if path.Duration <= 0 {
			t.Errorf("路径时长应为正数, 实际 %f", path.Duration)
		}
	})

	t.Run("自定义配置", func(t *testing.T) {
		customCfg := WalkPathConfig{
			MoveSpeed:          2.0,
			LookSpeed:          0.8,
			NarrowPathSpeed:    1.0,
			NormalSpeed:        2.0,
			StartDelay:         1.0,
			FOV:                90,
			NarrowThreshold:    1.5,
			AntiMotionSickness: true,
			CameraSmoothing:    0.9,
			MaxHeightChange:    0.1,
			MaxLookAngleChange: 10.0,
		}
		path := GenerateVirtualWalkPath(site, customCfg)
		if path == nil {
			t.Fatalf("GenerateVirtualWalkPath 返回 nil")
		}
		if len(path.Waypoints) < 10 {
			t.Errorf("路径点数量不足: 期望至少 10 个, 实际 %d", len(path.Waypoints))
		}
	})

	t.Run("无柱栈道", func(t *testing.T) {
		noPillarSite := createTestSite(1, models.PlankTypeNoPillar, 30, 1000.0)
		path := GenerateVirtualWalkPath(noPillarSite)
		if path == nil {
			t.Fatalf("GenerateVirtualWalkPath 返回 nil")
		}
		if len(path.Waypoints) < 10 {
			t.Errorf("路径点数量不足: 期望至少 10 个, 实际 %d", len(path.Waypoints))
		}
	})

	t.Run("依崖栈道", func(t *testing.T) {
		cliffSite := createTestSite(1, models.PlankTypeCliffHugging, 30, 1000.0)
		path := GenerateVirtualWalkPath(cliffSite)
		if path == nil {
			t.Fatalf("GenerateVirtualWalkPath 返回 nil")
		}
		if len(path.Waypoints) < 10 {
			t.Errorf("路径点数量不足: 期望至少 10 个, 实际 %d", len(path.Waypoints))
		}
	})

	t.Run("故事点验证", func(t *testing.T) {
		siteWithStory := createTestSite(1, models.PlankTypeStandard, 30, 1000.0)
		path := GenerateVirtualWalkPath(siteWithStory)
		if path == nil {
			t.Fatalf("GenerateVirtualWalkPath 返回 nil")
		}
		if len(path.StoryPoints) == 0 {
			t.Errorf("故事点不应为空")
		}
	})
}

func TestGenerateWaypoints(t *testing.T) {
	site := createTestSite(1, models.PlankTypeStandard, 30, 1000.0)
	plankCfg := form_comparator.BuildPlankTypeConfig(site, models.PlankTypeStandard)

	t.Run("路径点数量", func(t *testing.T) {
		cfg := DefaultWalkConfig
		waypoints := generateWaypoints(site, plankCfg, cfg)
		if len(waypoints) < 10 {
			t.Errorf("路径点数量不足: 期望至少 10 个, 实际 %d", len(waypoints))
		}
		minExpected := site.BeamCount*2 + 2
		if len(waypoints) < minExpected {
			t.Errorf("路径点数量不足: 期望至少 %d 个, 实际 %d", minExpected, len(waypoints))
		}
	})

	t.Run("坐标范围验证", func(t *testing.T) {
		cfg := DefaultWalkConfig
		waypoints := generateWaypoints(site, plankCfg, cfg)
		for i, wp := range waypoints {
			if math.IsNaN(wp.X) || math.IsNaN(wp.Y) || math.IsNaN(wp.Z) {
				t.Errorf("路径点 %d 坐标包含 NaN", i)
			}
			if math.IsInf(wp.X, 0) || math.IsInf(wp.Y, 0) || math.IsInf(wp.Z, 0) {
				t.Errorf("路径点 %d 坐标包含 Inf", i)
			}
		}
	})

	t.Run("朝向点验证", func(t *testing.T) {
		cfg := DefaultWalkConfig
		waypoints := generateWaypoints(site, plankCfg, cfg)
		for i, wp := range waypoints {
			if math.IsNaN(wp.LookAtX) || math.IsNaN(wp.LookAtY) || math.IsNaN(wp.LookAtZ) {
				t.Errorf("路径点 %d 朝向点包含 NaN", i)
			}
		}
	})

	t.Run("速度验证", func(t *testing.T) {
		cfg := DefaultWalkConfig
		waypoints := generateWaypoints(site, plankCfg, cfg)
		for i, wp := range waypoints {
			if wp.MoveSpeed < 0.1 {
				t.Errorf("路径点 %d 速度过小: %f, 应不小于 0.1", i, wp.MoveSpeed)
			}
			if wp.MoveSpeed > cfg.NormalSpeed*2 {
				t.Errorf("路径点 %d 速度过大: %f, 应不超过 %f", i, wp.MoveSpeed, cfg.NormalSpeed*2)
			}
		}
	})

	t.Run("FOV 验证", func(t *testing.T) {
		cfg := DefaultWalkConfig
		waypoints := generateWaypoints(site, plankCfg, cfg)
		for i, wp := range waypoints {
			if wp.FOV <= 0 || wp.FOV > 180 {
				t.Errorf("路径点 %d FOV 不合理: %f, 应在 (0, 180] 范围内", i, wp.FOV)
			}
		}
	})

	t.Run("起始点验证", func(t *testing.T) {
		cfg := DefaultWalkConfig
		waypoints := generateWaypoints(site, plankCfg, cfg)
		firstWP := waypoints[0]
		expectedY := plankCfg.PillarHeight + 1.6
		if math.Abs(firstWP.Y-expectedY) > 0.01 {
			t.Errorf("起始点Y坐标不正确: 期望 %f, 实际 %f", expectedY, firstWP.Y)
		}
	})
}

func TestInterpolatePath(t *testing.T) {
	site := createTestSite(1, models.PlankTypeStandard, 20, 1000.0)
	plankCfg := form_comparator.BuildPlankTypeConfig(site, models.PlankTypeStandard)

	t.Run("路径插值密度", func(t *testing.T) {
		cfg := DefaultWalkConfig
		waypoints := generateWaypoints(site, plankCfg, cfg)
		numSteps := int(float64(site.BeamCount)*0.5 / 0.25)
		expectedMin := numSteps + 2
		if len(waypoints) < expectedMin {
			t.Errorf("插值后路径点数量不足: 期望至少 %d, 实际 %d", expectedMin, len(waypoints))
		}
	})

	t.Run("路径点间距均匀性", func(t *testing.T) {
		cfg := DefaultWalkConfig
		waypoints := generateWaypoints(site, plankCfg, cfg)
		var distances []float64
		for i := 1; i < len(waypoints); i++ {
			dx := waypoints[i].X - waypoints[i-1].X
			dy := waypoints[i].Y - waypoints[i-1].Y
			dz := waypoints[i].Z - waypoints[i-1].Z
			dist := math.Sqrt(dx*dx + dy*dy + dz*dz)
			distances = append(distances, dist)
		}

		avgDist := 0.0
		for _, d := range distances {
			avgDist += d
		}
		avgDist /= float64(len(distances))

		for i, d := range distances {
			if i == 0 || i == len(distances)-1 {
				continue
			}
			ratio := d / avgDist
			if ratio < 0.1 || ratio > 3.0 {
				t.Errorf("路径点 %d 间距异常: %f, 平均间距 %f, 比率 %f", i, d, avgDist, ratio)
			}
		}
	})

	t.Run("X坐标单调递增", func(t *testing.T) {
		cfg := DefaultWalkConfig
		waypoints := generateWaypoints(site, plankCfg, cfg)
		for i := 1; i < len(waypoints); i++ {
			if waypoints[i].X <= waypoints[i-1].X {
				t.Errorf("X坐标应单调递增: 点 %d X=%f, 点 %d X=%f", i-1, waypoints[i-1].X, i, waypoints[i].X)
			}
		}
	})

	t.Run("高度变化平滑性", func(t *testing.T) {
		cfg := DefaultWalkConfig
		cfg.AntiMotionSickness = true
		waypoints := generateWaypoints(site, plankCfg, cfg)

		maxDeltaY := cfg.MaxHeightChange * 0.25
		for i := 1; i < len(waypoints); i++ {
			deltaY := math.Abs(waypoints[i].Y - waypoints[i-1].Y)
			if deltaY > maxDeltaY*1.01 {
				t.Errorf("高度变化过大: 点 %d 到 %d 变化 %f, 最大允许 %f", i-1, i, deltaY, maxDeltaY)
			}
		}
	})
}

func TestCalculateViewTransition(t *testing.T) {
	site := createTestSite(1, models.PlankTypeStandard, 30, 1000.0)
	plankCfg := form_comparator.BuildPlankTypeConfig(site, models.PlankTypeStandard)

	t.Run("视角变化率限制", func(t *testing.T) {
		cfg := DefaultWalkConfig
		cfg.AntiMotionSickness = true
		waypoints := generateWaypoints(site, plankCfg, cfg)

		maxLookChange := cfg.MaxLookAngleChange * 0.25
		for i := 1; i < len(waypoints); i++ {
			deltaX := math.Abs(waypoints[i].LookAtX - waypoints[i-1].LookAtX)
			deltaY := math.Abs(waypoints[i].LookAtY - waypoints[i-1].LookAtY)
			deltaZ := math.Abs(waypoints[i].LookAtZ - waypoints[i-1].LookAtZ)

			if deltaX > maxLookChange*5.0*1.01 {
				t.Errorf("LookAtX 变化过大: 点 %d 到 %d 变化 %f, 最大允许 %f", i-1, i, deltaX, maxLookChange*5.0)
			}
			if deltaY > maxLookChange*1.01 {
				t.Errorf("LookAtY 变化过大: 点 %d 到 %d 变化 %f, 最大允许 %f", i-1, i, deltaY, maxLookChange)
			}
			if deltaZ > maxLookChange*2.0*1.01 {
				t.Errorf("LookAtZ 变化过大: 点 %d 到 %d 变化 %f, 最大允许 %f", i-1, i, deltaZ, maxLookChange*2.0)
			}
		}
	})

	t.Run("无防眩晕模式视角变化", func(t *testing.T) {
		cfg := DefaultWalkConfig
		cfg.AntiMotionSickness = false
		waypoints := generateWaypoints(site, plankCfg, cfg)

		hasSpecialView := false
		for _, wp := range waypoints {
			if wp.LookAtY < wp.Y-0.5 {
				hasSpecialView = true
				break
			}
		}
		if !hasSpecialView {
			t.Errorf("无防眩晕模式应包含特殊视角")
		}
	})

	t.Run("视角过渡计算", func(t *testing.T) {
		cfg := DefaultWalkConfig
		cfg.AntiMotionSickness = true
		waypoints := generateWaypoints(site, plankCfg, cfg)

		metrics := CalculateWalkMetrics(&models.VirtualWalkPath{
			Waypoints: waypoints,
			Duration:  100.0,
		})

		if metrics.MaxViewAngleChange <= 0 {
			t.Errorf("最大视角变化率应为正数, 实际 %f", metrics.MaxViewAngleChange)
		}

		maxAllowed := 1000.0
		if metrics.MaxViewAngleChange > maxAllowed {
			t.Errorf("最大视角变化率过大: %f, 应不超过 %f", metrics.MaxViewAngleChange, maxAllowed)
		}
	})
}

func TestGenerateStoryPoints(t *testing.T) {
	t.Run("已有遗址故事点", func(t *testing.T) {
		points := GetStoryPoints(1)
		if points == nil {
			t.Fatalf("GetStoryPoints(1) 返回 nil")
		}
		if len(points) < 2 {
			t.Errorf("遗址1的故事点数量不足: 期望至少 2 个, 实际 %d", len(points))
		}
		for i, p := range points {
			if p.TimeOffset < 0 {
				t.Errorf("故事点 %d 时间偏移不能为负: %f", i, p.TimeOffset)
			}
			if p.Title == "" {
				t.Errorf("故事点 %d 标题不能为空", i)
			}
			if p.Content == "" {
				t.Errorf("故事点 %d 内容不能为空", i)
			}
		}
	})

	t.Run("默认故事点", func(t *testing.T) {
		site := createTestSite(999, models.PlankTypeStandard, 30, 1000.0)
		path := GenerateVirtualWalkPath(site)
		if path == nil {
			t.Fatalf("GenerateVirtualWalkPath 返回 nil")
		}
		if len(path.StoryPoints) < 2 {
			t.Errorf("默认故事点数量不足: 期望至少 2 个, 实际 %d", len(path.StoryPoints))
		}
	})

	t.Run("故事点时间顺序", func(t *testing.T) {
		points := GetStoryPoints(1)
		for i := 1; i < len(points); i++ {
			if points[i].TimeOffset <= points[i-1].TimeOffset {
				t.Errorf("故事点时间应递增: 点 %d 时间 %f, 点 %d 时间 %f", i-1, points[i-1].TimeOffset, i, points[i].TimeOffset)
			}
		}
	})

	t.Run("所有遗址故事点", func(t *testing.T) {
		for siteID := 1; siteID <= 10; siteID++ {
			points := GetStoryPoints(siteID)
			if points == nil {
				t.Errorf("遗址 %d 故事点不应为 nil", siteID)
				continue
			}
			if len(points) < 2 {
				t.Errorf("遗址 %d 故事点数量不足: %d", siteID, len(points))
			}
		}
	})

	t.Run("不存在的遗址", func(t *testing.T) {
		points := GetStoryPoints(9999)
		if points != nil {
			t.Errorf("不存在的遗址应返回 nil, 实际 %v", points)
		}
	})
}

func TestApplyAntiMotionSickness(t *testing.T) {
	site := createTestSite(1, models.PlankTypeStandard, 30, 1000.0)
	plankCfg := form_comparator.BuildPlankTypeConfig(site, models.PlankTypeStandard)

	t.Run("视角变化率限制", func(t *testing.T) {
		cfg := DefaultWalkConfig
		cfg.AntiMotionSickness = true
		cfg.MaxLookAngleChange = 15.0
		waypoints := generateWaypoints(site, plankCfg, cfg)

		maxLookChange := cfg.MaxLookAngleChange * 0.25
		for i := 1; i < len(waypoints); i++ {
			deltaY := math.Abs(waypoints[i].LookAtY - waypoints[i-1].LookAtY)
			if deltaY > maxLookChange*1.01 {
				t.Errorf("防眩晕模式下 LookAtY 变化过大: %f > %f", deltaY, maxLookChange)
			}
		}
	})

	t.Run("速度指数平滑", func(t *testing.T) {
		cfg := DefaultWalkConfig
		cfg.AntiMotionSickness = true
		waypoints := generateWaypoints(site, plankCfg, cfg)

		for i := 2; i < len(waypoints); i++ {
			speedDiff := math.Abs(waypoints[i].MoveSpeed - waypoints[i-1].MoveSpeed)
			prevDiff := math.Abs(waypoints[i-1].MoveSpeed - waypoints[i-2].MoveSpeed)
			if speedDiff > prevDiff*2 && speedDiff > 0.1 {
				t.Errorf("防眩晕模式下速度变化应平滑: 点 %d 速度变化 %f, 前一变化 %f", i, speedDiff, prevDiff)
			}
		}
	})

	t.Run("FOV 锁定", func(t *testing.T) {
		cfg := DefaultWalkConfig
		cfg.AntiMotionSickness = true
		cfg.FOV = 75.0
		waypoints := generateWaypoints(site, plankCfg, cfg)

		for i, wp := range waypoints {
			if math.Abs(wp.FOV-cfg.FOV) > 0.01 {
				t.Errorf("防眩晕模式下 FOV 应锁定: 点 %d FOV=%f, 期望 %f", i, wp.FOV, cfg.FOV)
			}
		}
	})

	t.Run("相机震动抑制", func(t *testing.T) {
		cfg := DefaultWalkConfig
		cfg.AntiMotionSickness = true
		waypoints := generateWaypoints(site, plankCfg, cfg)

		prevDY := 0.0
		for i := 1; i < len(waypoints); i++ {
			dY := waypoints[i].LookAtY - waypoints[i-1].LookAtY
			if i > 1 {
				acceleration := math.Abs(dY - prevDY)
				if acceleration > cfg.MaxLookAngleChange*0.5 {
					t.Errorf("相机震动过大: 点 %d 加速度 %f", i, acceleration)
				}
			}
			prevDY = dY
		}
	})

	t.Run("高度变化限制", func(t *testing.T) {
		cfg := DefaultWalkConfig
		cfg.AntiMotionSickness = true
		cfg.MaxHeightChange = 0.15
		waypoints := generateWaypoints(site, plankCfg, cfg)

		maxDeltaY := cfg.MaxHeightChange * 0.25
		for i := 1; i < len(waypoints); i++ {
			deltaY := math.Abs(waypoints[i].Y - waypoints[i-1].Y)
			if deltaY > maxDeltaY*1.01 {
				t.Errorf("高度变化过大: %f > %f", deltaY, maxDeltaY)
			}
		}
	})

	t.Run("关闭防眩晕模式", func(t *testing.T) {
		cfg := DefaultWalkConfig
		cfg.AntiMotionSickness = false
		cfg.FOV = 75.0
		noPillarSite := createTestSite(1, models.PlankTypeNoPillar, 30, 1000.0)
		noPillarPlankCfg := form_comparator.BuildPlankTypeConfig(noPillarSite, models.PlankTypeNoPillar)
		waypoints := generateWaypoints(noPillarSite, noPillarPlankCfg, cfg)

		hasFOVChange := false
		for _, wp := range waypoints {
			if math.Abs(wp.FOV-cfg.FOV) > 0.01 {
				hasFOVChange = true
				break
			}
		}
		if !hasFOVChange {
			t.Errorf("关闭防眩晕模式后 FOV 应有变化")
		}
	})
}

func TestCalculateAdventureLevel(t *testing.T) {
	t.Run("标准栈道低海拔", func(t *testing.T) {
		site := createTestSite(1, models.PlankTypeStandard, 50, 500.0)
		level := GetAdventureLevel(site)
		if level < 3 || level > 5 {
			t.Errorf("标准栈道低海拔惊险程度不合理: %d, 应在 3-5 之间", level)
		}
	})

	t.Run("无柱栈道", func(t *testing.T) {
		site := createTestSite(1, models.PlankTypeNoPillar, 50, 500.0)
		level := GetAdventureLevel(site)
		if level < 6 || level > 8 {
			t.Errorf("无柱栈道惊险程度不合理: %d, 应在 6-8 之间", level)
		}
	})

	t.Run("依崖栈道", func(t *testing.T) {
		site := createTestSite(1, models.PlankTypeCliffHugging, 50, 500.0)
		level := GetAdventureLevel(site)
		if level < 7 || level > 9 {
			t.Errorf("依崖栈道惊险程度不合理: %d, 应在 7-9 之间", level)
		}
	})

	t.Run("高海拔加成", func(t *testing.T) {
		site1 := createTestSite(1, models.PlankTypeStandard, 50, 500.0)
		level1 := GetAdventureLevel(site1)

		site2 := createTestSite(1, models.PlankTypeStandard, 50, 3000.0)
		level2 := GetAdventureLevel(site2)

		if level2 <= level1 {
			t.Errorf("高海拔应增加惊险程度: 低海拔 %d, 高海拔 %d", level1, level2)
		}
	})

	t.Run("多横梁加成", func(t *testing.T) {
		site1 := createTestSite(1, models.PlankTypeStandard, 50, 500.0)
		level1 := GetAdventureLevel(site1)

		site2 := createTestSite(1, models.PlankTypeStandard, 150, 500.0)
		level2 := GetAdventureLevel(site2)

		if level2 < level1 {
			t.Errorf("多横梁不应降低惊险程度: 少横梁 %d, 多横梁 %d", level1, level2)
		}
	})

	t.Run("最大等级限制", func(t *testing.T) {
		site := createTestSite(1, models.PlankTypeCliffHugging, 200, 3000.0)
		level := GetAdventureLevel(site)
		if level > 10 {
			t.Errorf("惊险程度不应超过 10: %d", level)
		}
	})

	t.Run("空栈道类型", func(t *testing.T) {
		site := createTestSite(1, "", 50, 500.0)
		level := GetAdventureLevel(site)
		if level < 3 || level > 5 {
			t.Errorf("空类型栈道惊险程度不合理: %d, 应在 3-5 之间", level)
		}
	})
}

func TestGetFirstPersonEffects(t *testing.T) {
	t.Run("标准栈道特效", func(t *testing.T) {
		effects := GetFirstPersonEffects(models.PlankTypeStandard)
		if effects == nil {
			t.Fatalf("GetFirstPersonEffects 返回 nil")
		}
		if effects["anti_motion_sickness"] != true {
			t.Errorf("应开启防眩晕模式")
		}
		fovLocked, ok := effects["fov_locked"].(bool)
		if !ok || !fovLocked {
			t.Errorf("FOV 应锁定")
		}
		smoothing, ok := effects["camera_smoothing"].(float64)
		if !ok || smoothing < 0.8 || smoothing > 0.9 {
			t.Errorf("相机平滑系数不合理: %v", effects["camera_smoothing"])
		}
		headBob, ok := effects["headBobAmp"].(float64)
		if !ok || headBob < 0 || headBob > 0.1 {
			t.Errorf("头部晃动幅度不合理: %v", effects["headBobAmp"])
		}
		cameraShake, ok := effects["cameraShake"].(float64)
		if !ok || cameraShake < 0 || cameraShake > 0.01 {
			t.Errorf("相机震动级别不合理: %v", effects["cameraShake"])
		}
	})

	t.Run("无柱栈道特效", func(t *testing.T) {
		effects := GetFirstPersonEffects(models.PlankTypeNoPillar)
		if effects == nil {
			t.Fatalf("GetFirstPersonEffects 返回 nil")
		}
		headBob, ok := effects["headBobAmp"].(float64)
		if !ok || headBob <= 0.03 {
			t.Errorf("无柱栈道头部晃动幅度应更大: %v", effects["headBobAmp"])
		}
		cameraShake, ok := effects["cameraShake"].(float64)
		if !ok || cameraShake <= 0.004 {
			t.Errorf("无柱栈道相机震动应更大: %v", effects["cameraShake"])
		}
		desc, ok := effects["description"].(string)
		if !ok || desc == "" {
			t.Errorf("无柱栈道应有描述")
		}
	})

	t.Run("依崖栈道特效", func(t *testing.T) {
		effects := GetFirstPersonEffects(models.PlankTypeCliffHugging)
		if effects == nil {
			t.Fatalf("GetFirstPersonEffects 返回 nil")
		}
		vignette, ok := effects["vignette"].(float64)
		if !ok || vignette <= 0.05 {
			t.Errorf("依崖栈道暗角强度应更大: %v", effects["vignette"])
		}
		desc, ok := effects["description"].(string)
		if !ok || desc == "" {
			t.Errorf("依崖栈道应有描述")
		}
	})

	t.Run("未知栈道类型", func(t *testing.T) {
		effects := GetFirstPersonEffects("unknown_type")
		if effects == nil {
			t.Fatalf("GetFirstPersonEffects 返回 nil")
		}
		if effects["anti_motion_sickness"] != true {
			t.Errorf("未知类型也应开启防眩晕模式")
		}
	})

	t.Run("参数范围验证", func(t *testing.T) {
		types := []string{
			models.PlankTypeStandard,
			models.PlankTypeNoPillar,
			models.PlankTypeCliffHugging,
		}
		for _, plankType := range types {
			effects := GetFirstPersonEffects(plankType)
			breathingRate, ok := effects["breathingRate"].(float64)
			if !ok || breathingRate < 0.8 || breathingRate > 1.5 {
				t.Errorf("%s 呼吸频率不合理: %v", plankType, effects["breathingRate"])
			}
			maxLookChange, ok := effects["max_look_angle_change_per_sec"].(float64)
			if !ok || maxLookChange <= 0 || maxLookChange > 60 {
				t.Errorf("%s 最大视角变化率不合理: %v", plankType, effects["max_look_angle_change_per_sec"])
			}
		}
	})
}

func TestCalculateWalkMetrics(t *testing.T) {
	site := createTestSite(1, models.PlankTypeStandard, 30, 1000.0)
	path := GenerateVirtualWalkPath(site)

	t.Run("正常路径指标", func(t *testing.T) {
		metrics := CalculateWalkMetrics(path)
		if metrics.TotalDistance <= 0 {
			t.Errorf("总距离应为正数: %f", metrics.TotalDistance)
		}
		if metrics.TotalDuration <= 0 {
			t.Errorf("总时长应为正数: %f", metrics.TotalDuration)
		}
		if metrics.AverageSpeed <= 0 {
			t.Errorf("平均速度应为正数: %f", metrics.AverageSpeed)
		}
		if metrics.MaxHeight < metrics.MinHeight {
			t.Errorf("最大高度不应小于最小高度: 最大 %f, 最小 %f", metrics.MaxHeight, metrics.MinHeight)
		}
		if metrics.ElevationRange < 0 {
			t.Errorf("海拔变化范围不应为负: %f", metrics.ElevationRange)
		}
		if metrics.MaxViewAngleChange < 0 {
			t.Errorf("最大视角变化率不应为负: %f", metrics.MaxViewAngleChange)
		}
	})

	t.Run("空路径", func(t *testing.T) {
		metrics := CalculateWalkMetrics(nil)
		emptyMetrics := WalkMetrics{}
		if metrics != emptyMetrics {
			t.Errorf("空路径应返回空指标: %+v", metrics)
		}
	})

	t.Run("路径点不足", func(t *testing.T) {
		shortPath := &models.VirtualWalkPath{
			Waypoints: []models.Waypoint{{X: 0, Y: 0, Z: 0}},
		}
		metrics := CalculateWalkMetrics(shortPath)
		emptyMetrics := WalkMetrics{}
		if metrics != emptyMetrics {
			t.Errorf("路径点不足应返回空指标: %+v", metrics)
		}
	})

	t.Run("零时长路径", func(t *testing.T) {
		zeroDurationPath := &models.VirtualWalkPath{
			Waypoints: []models.Waypoint{
				{X: 0, Y: 0, Z: 0},
				{X: 1, Y: 0, Z: 0},
			},
			Duration: 0,
		}
		metrics := CalculateWalkMetrics(zeroDurationPath)
		if metrics.AverageSpeed != 0 {
			t.Errorf("零时长路径平均速度应为 0: %f", metrics.AverageSpeed)
		}
	})

	t.Run("数值范围验证", func(t *testing.T) {
		metrics := CalculateWalkMetrics(path)
		if metrics.AverageSpeed > 10 {
			t.Errorf("平均速度不合理: %f m/s", metrics.AverageSpeed)
		}
		if metrics.MaxViewAngleChange > 1000 {
			t.Errorf("最大视角变化率不合理: %f 度/秒", metrics.MaxViewAngleChange)
		}
	})
}

func TestGetDefaultWalkConfig(t *testing.T) {
	cfg := GetDefaultWalkConfig()

	if cfg.MoveSpeed <= 0 {
		t.Errorf("MoveSpeed 应为正数: %f", cfg.MoveSpeed)
	}
	if cfg.FOV <= 0 || cfg.FOV > 180 {
		t.Errorf("FOV 不合理: %f", cfg.FOV)
	}
	if cfg.CameraSmoothing < 0 || cfg.CameraSmoothing > 1 {
		t.Errorf("CameraSmoothing 应在 0-1 之间: %f", cfg.CameraSmoothing)
	}
	if !cfg.AntiMotionSickness {
		t.Errorf("默认应开启防眩晕模式")
	}
	if cfg.MaxLookAngleChange <= 0 {
		t.Errorf("MaxLookAngleChange 应为正数: %f", cfg.MaxLookAngleChange)
	}
	if cfg.MaxHeightChange <= 0 {
		t.Errorf("MaxHeightChange 应为正数: %f", cfg.MaxHeightChange)
	}
}

func TestLerp(t *testing.T) {
	tests := []struct {
		a, b, t float64
		want    float64
	}{
		{0, 10, 0, 0},
		{0, 10, 1, 10},
		{0, 10, 0.5, 5},
		{10, 20, 0.3, 13},
		{-10, 10, 0.5, 0},
	}

	for _, tt := range tests {
		got := lerp(tt.a, tt.b, tt.t)
		if math.Abs(got-tt.want) > 0.001 {
			t.Errorf("lerp(%f, %f, %f) = %f, 期望 %f", tt.a, tt.b, tt.t, got, tt.want)
		}
	}
}

func TestClampAngleChange(t *testing.T) {
	tests := []struct {
		prev, curr, max float64
		want            float64
	}{
		{0, 5, 10, 5},
		{0, 15, 10, 10},
		{0, -15, 10, -10},
		{100, 105, 10, 105},
		{100, 120, 10, 110},
	}

	for _, tt := range tests {
		got := clampAngleChange(tt.prev, tt.curr, tt.max)
		if math.Abs(got-tt.want) > 0.001 {
			t.Errorf("clampAngleChange(%f, %f, %f) = %f, 期望 %f", tt.prev, tt.curr, tt.max, got, tt.want)
		}
	}
}
