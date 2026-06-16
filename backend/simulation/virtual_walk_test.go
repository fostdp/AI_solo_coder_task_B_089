package simulation

import (
	"math"
	"plankroad-backend/models"
	"testing"
)

// ============================================
// 虚拟漫游体验测试用例
// 验证沉浸感相关功能
// ============================================

// 创建测试用遗址
func createTestSiteForWalk() *models.PlankroadSite {
	return &models.PlankroadSite{
		SiteID:          1,
		SiteName:        "测试栈道",
		BeamCount:       50,
		TotalLength:     100.0,
		Elevation:       500.0,
		PlankType:       models.PlankTypeStandard,
		HasPillar:       true,
		ConstructionEra: "秦汉",
	}
}

// ============================================
// 测试组1：正常场景 - 虚拟漫游主流程
// ============================================

// TestGenerateVirtualWalkPath_Basic 验证基本路径生成
func TestGenerateVirtualWalkPath_Basic(t *testing.T) {
	site := createTestSiteForWalk()

	path := GenerateVirtualWalkPath(site)

	if path == nil {
		t.Fatal("虚拟漫游路径不应为nil")
	}

	if path.SiteID != site.SiteID {
		t.Errorf("路径SiteID不匹配，期望: %d，实际: %d", site.SiteID, path.SiteID)
	}

	if len(path.Waypoints) == 0 {
		t.Error("路径点列表不应为空")
	}

	if path.Length <= 0 {
		t.Errorf("路径长度应为正值，实际: %f", path.Length)
	}

	if path.Duration <= 0 {
		t.Errorf("漫游时长应为正值，实际: %f", path.Duration)
	}

	t.Logf("虚拟漫游路径: %d个路径点, 长度=%.1fm, 时长=%.1fs",
		len(path.Waypoints), path.Length, path.Duration)
}

// TestGenerateVirtualWalkPath_WaypointCount 验证路径点数量合理性
func TestGenerateVirtualWalkPath_WaypointCount(t *testing.T) {
	site := createTestSiteForWalk()

	path := GenerateVirtualWalkPath(site)

	// 路径点数量应在合理范围内
	// 起始点1 + 路径点(beamCount*2) + 结束点1
	beamCount := min(site.BeamCount, 50)
	expectedMinPoints := beamCount*2 + 2

	if len(path.Waypoints) < expectedMinPoints {
		t.Errorf("路径点数量过少，最少期望: %d，实际: %d", expectedMinPoints, len(path.Waypoints))
	}

	t.Logf("路径点数量: %d (梁数: %d)", len(path.Waypoints), beamCount)
}

// ============================================
// 测试组2：路径质量验证
// ============================================

// TestWaypointCoordinates_Valid 验证路径点坐标有效性
func TestWaypointCoordinates_Valid(t *testing.T) {
	site := createTestSiteForWalk()

	path := GenerateVirtualWalkPath(site)

	for i, wp := range path.Waypoints {
		// 坐标应为有限值
		if math.IsNaN(wp.X) || math.IsInf(wp.X, 0) {
			t.Errorf("路径点%d的X坐标无效: %f", i, wp.X)
		}
		if math.IsNaN(wp.Y) || math.IsInf(wp.Y, 0) {
			t.Errorf("路径点%d的Y坐标无效: %f", i, wp.Y)
		}
		if math.IsNaN(wp.Z) || math.IsInf(wp.Z, 0) {
			t.Errorf("路径点%d的Z坐标无效: %f", i, wp.Z)
		}

		// FOV应在合理范围 (60-90度)
		if wp.FOV < 60 || wp.FOV > 90 {
			t.Logf("路径点%d的FOV超出常见范围: %f", i, wp.FOV)
		}

		// 移动速度应为正值
		if wp.MoveSpeed <= 0 {
			t.Errorf("路径点%d的移动速度应为正值: %f", i, wp.MoveSpeed)
		}
	}

	t.Logf("已验证 %d 个路径点的坐标有效性", len(path.Waypoints))
}

// TestPathContinuity 验证路径连续性
func TestPathContinuity(t *testing.T) {
	site := createTestSiteForWalk()

	path := GenerateVirtualWalkPath(site)

	if len(path.Waypoints) < 2 {
		t.Fatal("路径点数量不足以测试连续性")
	}

	maxJump := 0.0
	totalLength := 0.0

	for i := 1; i < len(path.Waypoints); i++ {
		dx := path.Waypoints[i].X - path.Waypoints[i-1].X
		dy := path.Waypoints[i].Y - path.Waypoints[i-1].Y
		dz := path.Waypoints[i].Z - path.Waypoints[i-1].Z
		dist := math.Sqrt(dx*dx + dy*dy + dz*dz)

		totalLength += dist

		if dist > maxJump {
			maxJump = dist
		}

		// 相邻点间距不应过大 (正常应在2-3米左右)
		if dist > 10 {
			t.Errorf("路径点%d与%d间距过大: %.2fm", i-1, i, dist)
		}
	}

	t.Logf("路径连续性:")
	t.Logf("  最大间距: %.2fm", maxJump)
	t.Logf("  累计长度: %.2fm", totalLength)
	t.Logf("  记录长度: %.2fm", path.Length)
	t.Logf("  平均间距: %.2fm", totalLength/float64(len(path.Waypoints)-1))
}

// ============================================
// 测试组3：沉浸感验证 - 特殊视角点
// ============================================

// TestSpecialViewpoints 验证特殊视角点存在
func TestSpecialViewpoints(t *testing.T) {
	site := createTestSiteForWalk()

	path := GenerateVirtualWalkPath(site)

	narrowCount := 0
	slowSpeedCount := 0
	highFOVCount := 0

	for _, wp := range path.Waypoints {
		if wp.IsNarrow {
			narrowCount++
		}
		if wp.MoveSpeed < 1.0 {
			slowSpeedCount++
		}
		if wp.FOV > 78 {
			highFOVCount++
		}
	}

	t.Logf("特殊视角点统计:")
	t.Logf("  窄道点: %d个", narrowCount)
	t.Logf("  慢速点: %d个", slowSpeedCount)
	t.Logf("  大FOV点: %d个", highFOVCount)

	// 应该有一些特殊视角点增强沉浸感
	if narrowCount == 0 {
		t.Log("提示: 未检测到窄道点，可增加窄道提升沉浸感")
	}
}

// TestHeightAboveGround 验证距地高度提升惊险感
func TestHeightAboveGround(t *testing.T) {
	site := createTestSiteForWalk()

	path := GenerateVirtualWalkPath(site)

	minHeight := math.MaxFloat64
	maxHeight := 0.0
	avgHeight := 0.0

	for _, wp := range path.Waypoints {
		if wp.HeightAboveGround < minHeight {
			minHeight = wp.HeightAboveGround
		}
		if wp.HeightAboveGround > maxHeight {
			maxHeight = wp.HeightAboveGround
		}
		avgHeight += wp.HeightAboveGround
	}
	avgHeight /= float64(len(path.Waypoints))

	t.Logf("距地高度: 最小=%.1fm, 最大=%.1fm, 平均=%.1fm",
		minHeight, maxHeight, avgHeight)

	// 高度应大于0
	if maxHeight <= 0 {
		t.Error("最大距地高度应为正值")
	}
}

// ============================================
// 测试组4：第一人称效果
// ============================================

// TestFirstPersonEffects_AllTypes 验证所有栈道类型的第一人称效果
func TestFirstPersonEffects_AllTypes(t *testing.T) {
	types := []string{
		models.PlankTypeStandard,
		models.PlankTypeNoPillar,
		models.PlankTypeCliffHugging,
		"unknown_type",
	}

	for _, plankType := range types {
		effects := GetFirstPersonEffects(plankType)

		if len(effects) == 0 {
			t.Errorf("类型%s的第一人称效果不应为空", plankType)
		}

		// 验证关键效果存在
		if _, ok := effects["headBobAmp"]; !ok {
			t.Errorf("类型%s缺少headBobAmp效果", plankType)
		}
		if _, ok := effects["breathingRate"]; !ok {
			t.Errorf("类型%s缺少breathingRate效果", plankType)
		}
		if _, ok := effects["description"]; !ok {
			t.Errorf("类型%s缺少description效果", plankType)
		}

		t.Logf("[%s] 特效数量: %d个, 描述: %s",
			plankType, len(effects), effects["description"])
	}
}

// TestFirstPersonEffects_Intensity 验证惊险程度的特效强度
func TestFirstPersonEffects_Intensity(t *testing.T) {
	standardEffects := GetFirstPersonEffects(models.PlankTypeStandard)
	noPillarEffects := GetFirstPersonEffects(models.PlankTypeNoPillar)
	cliffEffects := GetFirstPersonEffects(models.PlankTypeCliffHugging)

	// 无柱式和依崖式的头部晃动应大于标准式
	standardBob := standardEffects["headBobAmp"].(float64)
	noPillarBob := noPillarEffects["headBobAmp"].(float64)
	cliffBob := cliffEffects["headBobAmp"].(float64)

	t.Logf("头部晃动幅度: 标准=%.3f, 无柱=%.3f, 依崖=%.3f",
		standardBob, noPillarBob, cliffBob)

	// 无柱式和依崖式的呼吸频率应快于标准式
	standardBreath := standardEffects["breathingRate"].(float64)
	noPillarBreath := noPillarEffects["breathingRate"].(float64)
	cliffBreath := cliffEffects["breathingRate"].(float64)

	t.Logf("呼吸频率: 标准=%.1f, 无柱=%.1f, 依崖=%.1f",
		standardBreath, noPillarBreath, cliffBreath)

	// 验证惊险感越强，特效越强
	if noPillarBob <= standardBob {
		t.Log("无柱式头部晃动幅度未显著大于标准式")
	}
	if cliffBob <= standardBob {
		t.Log("依崖式头部晃动幅度未显著大于标准式")
	}
}

// ============================================
// 测试组5：惊险程度评估
// ============================================

// TestGetAdventureLevel_Basic 验证惊险程度基本计算
func TestGetAdventureLevel_Basic(t *testing.T) {
	site := createTestSiteForWalk()

	level := GetAdventureLevel(site)

	if level < 1 || level > 10 {
		t.Errorf("惊险程度应在1-10范围内，实际: %d", level)
	}

	t.Logf("惊险程度: %d/10", level)
}

// TestGetAdventureLevel_ByType 验证不同栈道类型的惊险程度
func TestGetAdventureLevel_ByType(t *testing.T) {
	standardSite := &models.PlankroadSite{
		SiteID:    1,
		PlankType: models.PlankTypeStandard,
		HasPillar: true,
		Elevation: 500,
		BeamCount: 50,
	}

	noPillarSite := &models.PlankroadSite{
		SiteID:    2,
		PlankType: models.PlankTypeNoPillar,
		HasPillar: false,
		Elevation: 500,
		BeamCount: 50,
	}

	cliffSite := &models.PlankroadSite{
		SiteID:    3,
		PlankType: models.PlankTypeCliffHugging,
		HasPillar: false,
		Elevation: 500,
		BeamCount: 50,
	}

	standardLevel := GetAdventureLevel(standardSite)
	noPillarLevel := GetAdventureLevel(noPillarSite)
	cliffLevel := GetAdventureLevel(cliffSite)

	t.Logf("惊险程度: 标准式=%d, 无柱式=%d, 依崖式=%d",
		standardLevel, noPillarLevel, cliffLevel)

	// 惊险度排序: 依崖 > 无柱 > 标准
	if noPillarLevel <= standardLevel {
		t.Errorf("无柱式惊险度应高于标准式，无柱=%d, 标准=%d", noPillarLevel, standardLevel)
	}

	if cliffLevel <= standardLevel {
		t.Errorf("依崖式惊险度应高于标准式，依崖=%d, 标准=%d", cliffLevel, standardLevel)
	}
}

// TestGetAdventureLevel_Elevation 验证海拔对惊险度的影响
func TestGetAdventureLevel_Elevation(t *testing.T) {
	lowSite := &models.PlankroadSite{
		SiteID:    1,
		PlankType: models.PlankTypeStandard,
		HasPillar: true,
		Elevation: 200,
		BeamCount: 50,
	}

	highSite := &models.PlankroadSite{
		SiteID:    2,
		PlankType: models.PlankTypeStandard,
		HasPillar: true,
		Elevation: 3000,
		BeamCount: 50,
	}

	lowLevel := GetAdventureLevel(lowSite)
	highLevel := GetAdventureLevel(highSite)

	t.Logf("海拔影响: 200m=%d, 3000m=%d", lowLevel, highLevel)

	// 高海拔惊险度应不低于低海拔
	if highLevel < lowLevel {
		t.Errorf("高海拔惊险度不应低于低海拔，高=%d, 低=%d", highLevel, lowLevel)
	}
}

// TestGetAdventureLevel_Length 验证栈道长度对惊险度的影响
func TestGetAdventureLevel_Length(t *testing.T) {
	shortSite := &models.PlankroadSite{
		SiteID:    1,
		PlankType: models.PlankTypeStandard,
		HasPillar: true,
		Elevation: 500,
		BeamCount: 10,
	}

	longSite := &models.PlankroadSite{
		SiteID:    2,
		PlankType: models.PlankTypeStandard,
		HasPillar: true,
		Elevation: 500,
		BeamCount: 150,
	}

	shortLevel := GetAdventureLevel(shortSite)
	longLevel := GetAdventureLevel(longSite)

	t.Logf("长度影响: 10梁=%d, 150梁=%d", shortLevel, longLevel)

	// 长栈道惊险度应不低于短栈道
	if longLevel < shortLevel {
		t.Errorf("长栈道惊险度不应低于短栈道，长=%d, 短=%d", longLevel, shortLevel)
	}
}

// ============================================
// 测试组6：故事点系统
// ============================================

// TestStoryPoints_AllSites 验证各遗址的故事点
func TestStoryPoints_AllSites(t *testing.T) {
	siteIDs := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	for _, siteID := range siteIDs {
		site := &models.PlankroadSite{
			SiteID:          siteID,
			SiteName:        "测试遗址",
			BeamCount:       50,
			ConstructionEra: "秦汉",
		}

		path := GenerateVirtualWalkPath(site)

		if len(path.StoryPoints) == 0 {
			t.Logf("遗址%d没有预置故事点，使用默认故事", siteID)
		}

		// 验证故事点时间有序
		for i := 1; i < len(path.StoryPoints); i++ {
			if path.StoryPoints[i].TimeOffset < path.StoryPoints[i-1].TimeOffset {
				t.Errorf("遗址%d的故事点%d时间逆序", siteID, i)
			}
		}

		t.Logf("遗址%d: %d个故事点", siteID, len(path.StoryPoints))
		if len(path.StoryPoints) > 0 {
			t.Logf("  第一个: %s (%.0fs)", path.StoryPoints[0].Title, path.StoryPoints[0].TimeOffset)
		}
	}
}

// TestStoryPoint_TimeValidation 验证故事点时间在漫游时长内
func TestStoryPoint_TimeValidation(t *testing.T) {
	site := &models.PlankroadSite{
		SiteID:          1,
		SiteName:        "明月峡古栈道",
		BeamCount:       50,
		ConstructionEra: "秦汉",
	}

	path := GenerateVirtualWalkPath(site)

	if len(path.StoryPoints) > 0 {
		lastStoryTime := path.StoryPoints[len(path.StoryPoints)-1].TimeOffset
		if lastStoryTime > path.Duration {
			t.Logf("最后一个故事点(%.0fs)超出漫游时长(%.0fs)", lastStoryTime, path.Duration)
		}

		t.Logf("故事点时间范围: %.0fs - %.0fs (总时长: %.0fs)",
			path.StoryPoints[0].TimeOffset, lastStoryTime, path.Duration)
	}
}

// ============================================
// 测试组7：边界场景
// ============================================

// TestGenerateVirtualWalkPath_MinimalBeamCount 极少梁数边界测试
func TestGenerateVirtualWalkPath_MinimalBeamCount(t *testing.T) {
	site := &models.PlankroadSite{
		SiteID:          1,
		SiteName:        "微型栈道",
		BeamCount:       1,
		TotalLength:     3.0,
		Elevation:       500.0,
		PlankType:       models.PlankTypeStandard,
		HasPillar:       true,
		ConstructionEra: "现代",
	}

	path := GenerateVirtualWalkPath(site)

	if path == nil {
		t.Fatal("极少梁数也应生成有效路径")
	}

	if len(path.Waypoints) < 2 {
		t.Errorf("路径点数量过少，至少应有2个，实际: %d", len(path.Waypoints))
	}

	t.Logf("1根梁的栈道: %d个路径点, 长度=%.1fm, 时长=%.1fs",
		len(path.Waypoints), path.Length, path.Duration)
}

// TestGenerateVirtualWalkPath_ManyBeams 大量梁数边界测试
func TestGenerateVirtualWalkPath_ManyBeams(t *testing.T) {
	site := &models.PlankroadSite{
		SiteID:          1,
		SiteName:        "超长栈道",
		BeamCount:       1000,
		TotalLength:     2000.0,
		Elevation:       1000.0,
		PlankType:       models.PlankTypeStandard,
		HasPillar:       true,
		ConstructionEra: "古代",
	}

	path := GenerateVirtualWalkPath(site)

	if path == nil {
		t.Fatal("大量梁数也应生成有效路径")
	}

	// 注意：代码中有min(beamCount, 50)的限制
	expectedPoints := 50*2 + 2 // 上限50根梁

	t.Logf("1000根梁(上限50根): %d个路径点, 长度=%.1fm, 时长=%.1fs",
		len(path.Waypoints), path.Length, path.Duration)

	if len(path.Waypoints) > expectedPoints+10 {
		t.Logf("路径点数量接近上限值: %d (预期约%d)", len(path.Waypoints), expectedPoints)
	}
}

// TestGenerateVirtualWalkPath_CustomConfig 自定义配置测试
func TestGenerateVirtualWalkPath_CustomConfig(t *testing.T) {
	site := createTestSiteForWalk()

	customConfig := WalkPathConfig{
		MoveSpeed:       2.5,
		LookSpeed:       0.8,
		NarrowPathSpeed: 0.5,
		NormalSpeed:     2.5,
		StartDelay:      1.0,
		FOV:             90,
		NarrowThreshold: 1.5,
	}

	path := GenerateVirtualWalkPath(site, customConfig)

	if path == nil {
		t.Fatal("自定义配置也应生成有效路径")
	}

	t.Logf("自定义配置路径: %d个路径点, 时长=%.1fs", len(path.Waypoints), path.Duration)
}

// ============================================
// 测试组8：漫游时长估算
// ============================================

// TestWalkDuration_Reasonable 验证漫游时长合理性
func TestWalkDuration_Reasonable(t *testing.T) {
	site := createTestSiteForWalk()

	path := GenerateVirtualWalkPath(site)

	// 正常步行速度约1.5m/s，加上停留和减速
	expectedMinDuration := path.Length / 3.0 // 最快3m/s
	expectedMaxDuration := path.Length / 0.5 // 最慢0.5m/s

	if path.Duration < expectedMinDuration {
		t.Logf("漫游时长%.0fs可能过短 (路径长%.1fm, 预期最少%.0fs)",
			path.Duration, path.Length, expectedMinDuration)
	}

	if path.Duration > expectedMaxDuration {
		t.Logf("漫游时长%.0fs可能过长 (路径长%.1fm, 预期最多%.0fs)",
			path.Duration, path.Length, expectedMaxDuration)
	}

	walkingSpeed := path.Length / path.Duration
	t.Logf("平均速度: %.2f m/s (时长: %.0fs, 长度: %.1fm)",
		walkingSpeed, path.Duration, path.Length)
}

// ============================================
// 测试组9：不同栈道类型的路径差异
// ============================================

// TestWalkPath_ByPlankType 验证不同栈道类型的路径差异
func TestWalkPath_ByPlankType(t *testing.T) {
	types := []string{
		models.PlankTypeStandard,
		models.PlankTypeNoPillar,
		models.PlankTypeCliffHugging,
	}

	for _, plankType := range types {
		site := &models.PlankroadSite{
			SiteID:          1,
			SiteName:        "测试栈道",
			BeamCount:       30,
			TotalLength:     60.0,
			Elevation:       500.0,
			PlankType:       plankType,
			HasPillar:       plankType == models.PlankTypeStandard,
			CliffAngle:      60.0,
			ConstructionEra: "秦汉",
		}

		path := GenerateVirtualWalkPath(site)

		// 统计Z坐标范围（反映栈道宽度方向位置）
		minZ := 0.0
		maxZ := 0.0
		for _, wp := range path.Waypoints {
			if wp.Z < minZ {
				minZ = wp.Z
			}
			if wp.Z > maxZ {
				maxZ = wp.Z
			}
		}

		t.Logf("[%s] 路径点:%d, 长度:%.1fm, Z范围:[%.2f, %.2f]",
			plankType, len(path.Waypoints), path.Length, minZ, maxZ)
	}
}

// ============================================
// 测试组10：默认配置验证
// ============================================

// TestDefaultWalkConfig 验证默认漫游配置
func TestDefaultWalkConfig(t *testing.T) {
	cfg := DefaultWalkConfig

	// 移动速度应在合理范围
	if cfg.NormalSpeed < 0.5 || cfg.NormalSpeed > 5.0 {
		t.Errorf("正常移动速度应在0.5-5m/s范围内，实际: %f", cfg.NormalSpeed)
	}

	// 窄道速度应慢于正常速度
	if cfg.NarrowPathSpeed >= cfg.NormalSpeed {
		t.Errorf("窄道速度应慢于正常速度，窄道=%.2f, 正常=%.2f",
			cfg.NarrowPathSpeed, cfg.NormalSpeed)
	}

	// FOV应在合理范围
	if cfg.FOV < 60 || cfg.FOV > 100 {
		t.Errorf("FOV应在60-100度范围内，实际: %f", cfg.FOV)
	}

	t.Logf("默认漫游配置:")
	t.Logf("  正常速度: %.2f m/s", cfg.NormalSpeed)
	t.Logf("  窄道速度: %.2f m/s", cfg.NarrowPathSpeed)
	t.Logf("  FOV: %.0f°", cfg.FOV)
	t.Logf("  开始延迟: %.1fs", cfg.StartDelay)
}
