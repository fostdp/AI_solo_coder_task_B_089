package simulation

import (
	"math"
	"plankroad-backend/models"
	"testing"
)

// ============================================
// 栈道形式对比测试用例
// 验证三种栈道形式的受力特点
// ============================================

// 获取标准木材参数（测试用）
func getTestWoodProp() MaterialProps {
	return MaterialProps{
		ElasticModulus: 10000,
		AllowStress:    15,
		PoissonRatio:   0.3,
		Density:        550,
	}
}

// ============================================
// 测试组1：正常场景 - 三种栈道形式的承载力计算
// ============================================

// TestCalculatePlankCapacity_Standard 验证标准式简支梁承载力
func TestCalculatePlankCapacity_Standard(t *testing.T) {
	cfg := PlankTypeConfig{
		Type:       models.PlankTypeStandard,
		BeamLength: 2.5,
		HasPillar:  true,
	}
	woodProp := getTestWoodProp()

	maxMoment, maxShear, allowLoad := CalculatePlankCapacity(cfg, woodProp)

	// 验证弯矩不为零且为正
	if maxMoment <= 0 {
		t.Errorf("标准式最大弯矩应为正值，实际: %f", maxMoment)
	}

	// 验证剪力不为零且为正
	if maxShear <= 0 {
		t.Errorf("标准式最大剪力应为正值，实际: %f", maxShear)
	}

	// 验证容许承载力不为零且为正
	if allowLoad <= 0 {
		t.Errorf("标准式容许承载力应为正值，实际: %f", allowLoad)
	}

	// 简支梁公式验证: q = 8M/L²
	h := 0.30
	b := 0.25
	I := b * math.Pow(h, 3) / 12.0
	W := I / (h / 2.0)
	expectedMoment := woodProp.AllowStress * 1e6 * W
	expectedAllowLoad := 8 * expectedMoment / (2.5 * 2.5)

	if math.Abs(maxMoment-expectedMoment) > 0.001 {
		t.Errorf("标准式弯矩计算错误，期望: %f，实际: %f", expectedMoment, maxMoment)
	}

	if math.Abs(allowLoad-expectedAllowLoad) > 0.001 {
		t.Errorf("标准式承载力计算错误，期望: %f，实际: %f", expectedAllowLoad, allowLoad)
	}

	t.Logf("标准式: 最大弯矩=%.2f N·m, 最大剪力=%.2f N, 容许荷载=%.2f N/m", maxMoment, maxShear, allowLoad)
}

// TestCalculatePlankCapacity_NoPillar 验证无柱式悬臂梁承载力
func TestCalculatePlankCapacity_NoPillar(t *testing.T) {
	cfg := PlankTypeConfig{
		Type:       models.PlankTypeNoPillar,
		BeamLength: 2.0,
		HasPillar:  false,
	}
	woodProp := getTestWoodProp()

	maxMoment, maxShear, allowLoad := CalculatePlankCapacity(cfg, woodProp)

	if maxMoment <= 0 {
		t.Errorf("无柱式最大弯矩应为正值，实际: %f", maxMoment)
	}

	if allowLoad <= 0 {
		t.Errorf("无柱式容许承载力应为正值，实际: %f", allowLoad)
	}

	// 悬臂梁公式验证: q = 2M/L²
	h := 0.30
	b := 0.25
	I := b * math.Pow(h, 3) / 12.0
	W := I / (h / 2.0)
	expectedMoment := woodProp.AllowStress * 1e6 * W
	expectedAllowLoad := 2 * expectedMoment / (2.0 * 2.0)

	if math.Abs(allowLoad-expectedAllowLoad) > 0.001 {
		t.Errorf("无柱式承载力计算错误，期望: %f，实际: %f", expectedAllowLoad, allowLoad)
	}

	t.Logf("无柱式: 最大弯矩=%.2f N·m, 最大剪力=%.2f N, 容许荷载=%.2f N/m", maxMoment, maxShear, allowLoad)
}

// TestCalculatePlankCapacity_CliffHugging 验证依崖式斜梁承载力
func TestCalculatePlankCapacity_CliffHugging(t *testing.T) {
	cfg := PlankTypeConfig{
		Type:       models.PlankTypeCliffHugging,
		BeamLength: 1.5,
		CliffAngle: 60.0,
		HasPillar:  false,
	}
	woodProp := getTestWoodProp()

	maxMoment, maxShear, allowLoad := CalculatePlankCapacity(cfg, woodProp)

	if maxMoment <= 0 {
		t.Errorf("依崖式最大弯矩应为正值，实际: %f", maxMoment)
	}

	if allowLoad <= 0 {
		t.Errorf("依崖式容许承载力应为正值，实际: %f", allowLoad)
	}

	// 依崖式：岩壁倾角θ(与水平面夹角)，垂直受力分量为sinθ
	// θ=90°为垂直崖壁，承载力最大；θ=0°为平地，承载力→0
	h := 0.30
	b := 0.25
	I := b * math.Pow(h, 3) / 12.0
	W := I / (h / 2.0)
	expectedMoment := woodProp.AllowStress * 1e6 * W
	sinAngle := math.Sin(60.0 * math.Pi / 180.0)
	expectedAllowLoad := 8 * expectedMoment / (1.5 * 1.5) * sinAngle

	if math.Abs(allowLoad-expectedAllowLoad) > 0.001 {
		t.Errorf("依崖式承载力计算错误，期望: %f，实际: %f", expectedAllowLoad, allowLoad)
	}

	t.Logf("依崖式: 最大弯矩=%.2f N·m, 最大剪力=%.2f N, 容许荷载=%.2f N/m", maxMoment, maxShear, allowLoad)
}

// ============================================
// 测试组2：受力特点验证 - 三种形式的相对关系
// ============================================

// TestPlankCapacityComparison 验证三种栈道形式的承载力大小关系
// 预期：标准式 > 依崖式 > 无柱式（相同梁长条件下）
func TestPlankCapacityComparison(t *testing.T) {
	woodProp := getTestWoodProp()
	beamLength := 2.0

	standardCfg := PlankTypeConfig{
		Type:       models.PlankTypeStandard,
		BeamLength: beamLength,
		HasPillar:  true,
	}

	noPillarCfg := PlankTypeConfig{
		Type:       models.PlankTypeNoPillar,
		BeamLength: beamLength,
		HasPillar:  false,
	}

	cliffCfg := PlankTypeConfig{
		Type:       models.PlankTypeCliffHugging,
		BeamLength: beamLength,
		CliffAngle: 90.0,
		HasPillar:  false,
	}

	_, _, standardLoad := CalculatePlankCapacity(standardCfg, woodProp)
	_, _, noPillarLoad := CalculatePlankCapacity(noPillarCfg, woodProp)
	_, _, cliffLoad := CalculatePlankCapacity(cliffCfg, woodProp)

	t.Logf("承载力对比 - 标准式: %.2f N/m, 依崖式: %.2f N/m, 无柱式: %.2f N/m",
		standardLoad, cliffLoad, noPillarLoad)

	// 标准式简支梁承载力应约为无柱式悬臂梁的4倍（8M/L² vs 2M/L²）
	ratioStandardToNoPillar := standardLoad / noPillarLoad
	expectedRatio := 4.0
	if math.Abs(ratioStandardToNoPillar-expectedRatio) > 0.1 {
		t.Errorf("标准式与无柱式承载力比应为约4:1，实际比例: %.2f", ratioStandardToNoPillar)
	}

	t.Logf("标准式/无柱式承载力比: %.2f (理论值: 4.0)", ratioStandardToNoPillar)

	// 90度依崖式（垂直岩壁）承载力应小于标准式（cos(90°)=0，但实际使用合理角度）
	// 注：60度时cos60=0.5，承载力约为标准式的一半
	cliffCfg60 := PlankTypeConfig{
		Type:       models.PlankTypeCliffHugging,
		BeamLength: beamLength,
		CliffAngle: 60.0,
	}
	_, _, cliffLoad60 := CalculatePlankCapacity(cliffCfg60, woodProp)
	cliffRatio := cliffLoad60 / standardLoad
	if cliffRatio >= 1.0 {
		t.Errorf("60度依崖式承载力应小于标准式，实际比例: %.2f", cliffRatio)
	}

	t.Logf("依崖式(60°)/标准式承载力比: %.2f", cliffRatio)
}

// ============================================
// 测试组3：边界场景
// ============================================

// TestCalculatePlankCapacity_ZeroLength 零长度梁边界测试
func TestCalculatePlankCapacity_ZeroLength(t *testing.T) {
	cfg := PlankTypeConfig{
		Type:       models.PlankTypeStandard,
		BeamLength: 0,
	}
	woodProp := getTestWoodProp()

	maxMoment, maxShear, allowLoad := CalculatePlankCapacity(cfg, woodProp)

	// 弯矩和剪力应与长度无关（截面属性决定）
	if maxMoment <= 0 {
		t.Errorf("零长度梁的最大弯矩仍应由截面决定，实际: %f", maxMoment)
	}

	if maxShear <= 0 {
		t.Errorf("零长度梁的最大剪力仍应由截面决定，实际: %f", maxShear)
	}

	// 承载力可能出现无穷大（除以零），但实际代码应避免
	// 这里只验证不崩溃
	t.Logf("零长度梁: 弯矩=%.2f, 剪力=%.2f, 容许荷载=%.2f", maxMoment, maxShear, allowLoad)
}

// TestCalculatePlankCapacity_MinimalLength 极短梁边界测试
func TestCalculatePlankCapacity_MinimalLength(t *testing.T) {
	cfg := PlankTypeConfig{
		Type:       models.PlankTypeNoPillar,
		BeamLength: 0.1, // 10cm极短梁
	}
	woodProp := getTestWoodProp()

	_, _, allowLoad := CalculatePlankCapacity(cfg, woodProp)

	if allowLoad <= 0 {
		t.Errorf("极短梁承载力应为正值，实际: %f", allowLoad)
	}

	// 极短梁的承载力应该非常大（与L²成反比）
	if allowLoad < 100000 { // 10吨/米以上
		t.Errorf("10cm悬臂梁承载力应非常大，实际: %.2f N/m", allowLoad)
	}

	t.Logf("10cm悬臂梁承载力: %.2f N/m (%.2f 吨/米)", allowLoad, allowLoad/10000)
}

// TestCalculatePlankCapacity_LongBeam 长梁边界测试
func TestCalculatePlankCapacity_LongBeam(t *testing.T) {
	cfg := PlankTypeConfig{
		Type:       models.PlankTypeStandard,
		BeamLength: 10.0, // 10米长梁
	}
	woodProp := getTestWoodProp()

	_, _, allowLoad := CalculatePlankCapacity(cfg, woodProp)

	if allowLoad <= 0 {
		t.Errorf("长梁承载力应为正值，实际: %f", allowLoad)
	}

	// 长梁承载力应该较小
	t.Logf("10米简支梁承载力: %.2f N/m (%.2f 吨/米)", allowLoad, allowLoad/10000)
}

// TestCalculatePlankCapacity_CliffAngleBoundary 岩壁倾角边界测试
func TestCalculatePlankCapacity_CliffAngleBoundary(t *testing.T) {
	woodProp := getTestWoodProp()

	testAngles := []float64{0.0, 30.0, 45.0, 60.0, 75.0, 89.0}

	for _, angle := range testAngles {
		cfg := PlankTypeConfig{
			Type:       models.PlankTypeCliffHugging,
			BeamLength: 2.0,
			CliffAngle: angle,
		}

		_, _, allowLoad := CalculatePlankCapacity(cfg, woodProp)

		if allowLoad < 0 {
			t.Errorf("角度%.1f度时承载力为负: %f", angle, allowLoad)
		}

		t.Logf("依崖式角度%.1f度: 承载力=%.2f N/m", angle, allowLoad)
	}
}

// ============================================
// 测试组4：异常场景
// ============================================

// TestGetPlankTypeConfig_UnknownType 未知栈道类型测试
func TestGetPlankTypeConfig_UnknownType(t *testing.T) {
	cfg := GetPlankTypeConfig("unknown_type_xyz")

	// 应返回标准式作为默认
	if cfg.Type != models.PlankTypeStandard {
		t.Errorf("未知类型应返回标准式默认值，实际: %s", cfg.Type)
	}

	if cfg.BeamLength <= 0 {
		t.Errorf("默认配置应有合理的梁长，实际: %f", cfg.BeamLength)
	}

	t.Logf("未知类型返回默认配置: %s, 梁长=%.2fm", cfg.Type, cfg.BeamLength)
}

// TestGetPlankTypeConfig_EmptyType 空字符串类型测试
func TestGetPlankTypeConfig_EmptyType(t *testing.T) {
	cfg := GetPlankTypeConfig("")

	if cfg.Type != models.PlankTypeStandard {
		t.Errorf("空字符串类型应返回标准式默认值，实际: %s", cfg.Type)
	}

	t.Logf("空字符串返回默认配置: %s", cfg.Type)
}

// TestGetPlankTypeProsCons_AllTypes 优缺点获取测试
func TestGetPlankTypeProsCons_AllTypes(t *testing.T) {
	types := []string{
		models.PlankTypeStandard,
		models.PlankTypeNoPillar,
		models.PlankTypeCliffHugging,
		"unknown_type",
	}

	for _, plankType := range types {
		pros, cons := GetPlankTypeProsCons(plankType)

		if len(pros) == 0 {
			t.Errorf("类型%s的优点列表不应为空", plankType)
		}

		t.Logf("类型%s: 优点%d条, 缺点%d条", plankType, len(pros), len(cons))
	}
}

// ============================================
// 测试组5：材料用量计算
// ============================================

// TestCalculateMaterialUsage_Standard 标准式材料用量测试
func TestCalculateMaterialUsage_Standard(t *testing.T) {
	cfg := PlankTypeConfig{
		Type:         models.PlankTypeStandard,
		BeamLength:   2.5,
		HasPillar:    true,
		PillarHeight: 3.0,
		PillarCount:  1,
	}

	woodVolume, pillarVolume := CalculateMaterialUsage(cfg, 100)

	if woodVolume <= 0 {
		t.Errorf("木材用量应为正值，实际: %f", woodVolume)
	}

	if pillarVolume <= 0 {
		t.Errorf("立柱体积应为正值，实际: %f", pillarVolume)
	}

	// 验证计算
	expectedBeamVolume := 2.5 * 0.25 * 0.30 * 100
	expectedPillarVolume := 0.2 * 0.2 * 3.0 * 1 * 100

	if math.Abs(woodVolume-expectedBeamVolume-expectedPillarVolume) > 0.001 {
		t.Errorf("标准式木材用量计算错误，期望: %f，实际: %f", expectedBeamVolume+expectedPillarVolume, woodVolume)
	}

	t.Logf("标准式(100根梁): 木材总量=%.2f m³, 立柱体积=%.2f m³", woodVolume, pillarVolume)
}

// TestCalculateMaterialUsage_NoPillar 无柱式材料用量测试
func TestCalculateMaterialUsage_NoPillar(t *testing.T) {
	cfg := PlankTypeConfig{
		Type:        models.PlankTypeNoPillar,
		BeamLength:  2.0,
		HasPillar:   false,
		PillarCount: 0,
	}

	woodVolume, pillarVolume := CalculateMaterialUsage(cfg, 100)

	if pillarVolume != 0 {
		t.Errorf("无柱式立柱体积应为0，实际: %f", pillarVolume)
	}

	if woodVolume <= 0 {
		t.Errorf("无柱式木材用量应为正值，实际: %f", woodVolume)
	}

	t.Logf("无柱式(100根梁): 木材总量=%.2f m³, 立柱体积=%.2f m³", woodVolume, pillarVolume)
}

// ============================================
// 测试组6：配置构建
// ============================================

// TestBuildPlankTypeConfig_FromSite 从遗址信息构建配置测试
func TestBuildPlankTypeConfig_FromSite(t *testing.T) {
	site := &models.PlankroadSite{
		SiteID:          1,
		SiteName:        "测试栈道",
		PlankType:       models.PlankTypeCliffHugging,
		HasPillar:       false,
		CliffAngle:      75.0,
		BeamInsertDepth: 0.6,
	}

	cfg := BuildPlankTypeConfig(site, models.PlankTypeCliffHugging)

	if cfg.Type != models.PlankTypeCliffHugging {
		t.Errorf("栈道类型不匹配，期望: %s，实际: %s", models.PlankTypeCliffHugging, cfg.Type)
	}

	if cfg.HasPillar != false {
		t.Errorf("立柱设置不匹配，期望: false，实际: %v", cfg.HasPillar)
	}

	if math.Abs(cfg.CliffAngle-75.0) > 0.001 {
		t.Errorf("岩壁角度不匹配，期望: 75.0，实际: %f", cfg.CliffAngle)
	}

	if math.Abs(cfg.InsertDepth-0.6) > 0.001 {
		t.Errorf("插入深度不匹配，期望: 0.6，实际: %f", cfg.InsertDepth)
	}

	t.Logf("依崖式配置: 梁长=%.2fm, 插入深度=%.2fm, 角度=%.1f°", cfg.BeamLength, cfg.InsertDepth, cfg.CliffAngle)
}

// ============================================
// 测试组7：预设配置验证
// ============================================

// TestPlankTypePresets_Valid 预设配置有效性验证
func TestPlankTypePresets_Valid(t *testing.T) {
	types := []string{
		models.PlankTypeStandard,
		models.PlankTypeNoPillar,
		models.PlankTypeCliffHugging,
	}

	for _, plankType := range types {
		cfg, ok := PlankTypePresets[plankType]
		if !ok {
			t.Errorf("预设配置中缺少类型: %s", plankType)
			continue
		}

		if cfg.BeamLength <= 0 {
			t.Errorf("类型%s的梁长配置无效: %f", plankType, cfg.BeamLength)
		}

		if cfg.Description == "" {
			t.Errorf("类型%s缺少描述", plankType)
		}

		t.Logf("预设[%s]: 梁长=%.2fm, 立柱=%v, 描述=%s",
			plankType, cfg.BeamLength, cfg.HasPillar, cfg.Description[:20]+"...")
	}
}
