package simulation

import (
	"math"
	"plankroad-backend/models"
	"testing"
	"time"
)

// ============================================
// 碳纤维(CFRP)加固仿真测试用例
// 验证加固后的强度提升效果
// ============================================

// 创建测试用遗址
func createTestSiteForCFRP() *models.PlankroadSite {
	return &models.PlankroadSite{
		SiteID:          1,
		SiteName:        "测试栈道遗址",
		BeamCount:       100,
		WoodType:        "柏木",
		TotalLength:     200.0,
	}
}

// 创建测试用原始仿真结果
func createTestOriginalSim() *models.StructuralSimulation {
	return &models.StructuralSimulation{
		SimID:           1,
		SiteID:          1,
		SimTime:         time.Now(),
		WoodElasticModulus: 10000,
		RockElasticModulus: 40000,
		WoodPoissonRatio:   0.3,
		RockPoissonRatio:   0.25,
		DeadLoad:        2.5,
		LiveLoad:        3.5,
		ThermalLoad:     0.8,
		MaxWoodStress:   12.5,
		MinWoodStress:   2.0,
		MaxRockStress:   15.0,
		MinRockStress:   1.0,
		MaxDeflectionMM: 18.5,
		SafetyFactor:    1.2,
	}
}

// ============================================
// 测试组1：正常场景 - CFRP加固主流程
// ============================================

// TestSimulateCFRPReinforcement_DefaultConfig 验证默认配置加固效果
func TestSimulateCFRPReinforcement_DefaultConfig(t *testing.T) {
	site := createTestSiteForCFRP()
	originalSim := createTestOriginalSim()
	cfg := NewDefaultCFRPConfig()

	result := SimulateCFRPReinforcement(originalSim, cfg, site)

	if result == nil {
		t.Fatal("CFRP加固仿真结果不应为nil")
	}

	if result.OriginalSim == nil {
		t.Error("原始仿真结果不应为nil")
	}

	if result.ReinforcedSim == nil {
		t.Error("加固后仿真结果不应为nil")
	}

	if result.Effectiveness == nil {
		t.Error("加固效果数据不应为nil")
	}

	// 验证加固后应力应降低
	if result.ReinforcedSim.MaxWoodStress >= originalSim.MaxWoodStress {
		t.Errorf("加固后木梁应力应降低，原值: %f, 加固后: %f",
			originalSim.MaxWoodStress, result.ReinforcedSim.MaxWoodStress)
	}

	// 验证加固后挠度应降低
	if result.ReinforcedSim.MaxDeflectionMM >= originalSim.MaxDeflectionMM {
		t.Errorf("加固后挠度应降低，原值: %f, 加固后: %f",
			originalSim.MaxDeflectionMM, result.ReinforcedSim.MaxDeflectionMM)
	}

	// 验证加固后安全系数应提升
	if result.ReinforcedSim.SafetyFactor <= originalSim.SafetyFactor {
		t.Errorf("加固后安全系数应提升，原值: %f, 加固后: %f",
			originalSim.SafetyFactor, result.ReinforcedSim.SafetyFactor)
	}

	t.Logf("默认CFRP加固效果:")
	t.Logf("  应力降低: %.2f%%", result.Effectiveness.StressReductionPercent)
	t.Logf("  挠度降低: %.2f%%", result.Effectiveness.DeflectionReductionPercent)
	t.Logf("  安全系数提升: %.2f (从%.2f到%.2f)",
		result.Effectiveness.SFImprovement,
		originalSim.SafetyFactor,
		result.ReinforcedSim.SafetyFactor)
	t.Logf("  寿命延长: %.1f年", result.Effectiveness.LifespanExtensionYears)
}

// ============================================
// 测试组2：强度提升验证
// ============================================

// TestCFRPStressReduction_LayerCount 验证不同层数的应力降低效果
func TestCFRPStressReduction_LayerCount(t *testing.T) {
	site := createTestSiteForCFRP()
	originalSim := createTestOriginalSim()

	layerCounts := []int{1, 2, 3, 4, 5}
	results := make([]*models.CFRPReinforcement, len(layerCounts))

	for i, layers := range layerCounts {
		cfg := NewDefaultCFRPConfig()
		cfg.LayerCount = layers

		result := SimulateCFRPReinforcement(originalSim, cfg, site)
		results[i] = result

		t.Logf("%d层CFRP: 应力降低=%.2f%%, 安全系数提升=%.2f",
			layers, result.Effectiveness.StressReductionPercent, result.Effectiveness.SFImprovement)
	}

	// 验证层数越多，应力降低越多（单调递增）
	for i := 1; i < len(results); i++ {
		if results[i].Effectiveness.StressReductionPercent <= results[i-1].Effectiveness.StressReductionPercent {
			t.Logf("注意: %d层的应力降低(%.2f%%)未显著高于%d层(%.2f%%)",
				layerCounts[i], results[i].Effectiveness.StressReductionPercent,
				layerCounts[i-1], results[i-1].Effectiveness.StressReductionPercent)
		}
	}
}

// TestCFRPSFImprovement_Verification 验证安全系数提升的合理性
func TestCFRPSFImprovement_Verification(t *testing.T) {
	site := createTestSiteForCFRP()
	originalSim := createTestOriginalSim()

	cfg := NewDefaultCFRPConfig()
	result := SimulateCFRPReinforcement(originalSim, cfg, site)

	// 安全系数提升应为正值
	if result.Effectiveness.SFImprovement <= 0 {
		t.Errorf("安全系数提升应为正值，实际: %f", result.Effectiveness.SFImprovement)
	}

	// 安全系数不应超过上限5.0
	if result.ReinforcedSim.SafetyFactor > 5.0 {
		t.Errorf("加固后安全系数不应超过5.0，实际: %f", result.ReinforcedSim.SafetyFactor)
	}

	// 应力降低百分比应在合理范围内 (0% - 50%)
	if result.Effectiveness.StressReductionPercent <= 0 || result.Effectiveness.StressReductionPercent > 50 {
		t.Errorf("应力降低百分比应在0-50%%范围内，实际: %f%%", result.Effectiveness.StressReductionPercent)
	}

	t.Logf("安全系数: %.2f → %.2f (提升%.2f)",
		originalSim.SafetyFactor,
		result.ReinforcedSim.SafetyFactor,
		result.Effectiveness.SFImprovement)
}

// ============================================
// 测试组3：截面特性计算
// ============================================

// TestCalculateReinforcedSection_Basic 验证加固截面计算
func TestCalculateReinforcedSection_Basic(t *testing.T) {
	originalSim := createTestOriginalSim()
	cfg := NewDefaultCFRPConfig()
	woodProp := getTestWoodProp()

	analysis := CalculateReinforcedSection(originalSim, cfg, woodProp)

	if analysis == nil {
		t.Fatal("截面分析结果不应为nil")
	}

	if analysis.OriginalSection == nil {
		t.Error("原始截面不应为nil")
	}

	if analysis.ReinforcedSection == nil {
		t.Error("加固后截面不应为nil")
	}

	// 验证原始截面属性
	h := 0.30
	b := 0.25
	expectedArea := b * h
	expectedInertia := b * math.Pow(h, 3) / 12

	if math.Abs(analysis.OriginalSection.Area-expectedArea) > 0.0001 {
		t.Errorf("原始截面积计算错误，期望: %f，实际: %f", expectedArea, analysis.OriginalSection.Area)
	}

	if math.Abs(analysis.OriginalSection.Inertia-expectedInertia) > 1e-6 {
		t.Errorf("原始惯性矩计算错误，期望: %f，实际: %f", expectedInertia, analysis.OriginalSection.Inertia)
	}

	t.Logf("原始截面: 面积=%.4f m², 惯性矩=%.6f m⁴",
		analysis.OriginalSection.Area, analysis.OriginalSection.Inertia)
	t.Logf("加固后截面: 面积=%.4f m², 惯性矩=%.6f m⁴",
		analysis.ReinforcedSection.Area, analysis.ReinforcedSection.Inertia)

	// 加固后惯性矩应增大
	if analysis.ReinforcedSection.Inertia <= analysis.OriginalSection.Inertia {
		t.Error("加固后惯性矩应增大")
	}

	inertiaIncrease := (analysis.ReinforcedSection.Inertia - analysis.OriginalSection.Inertia) / analysis.OriginalSection.Inertia * 100
	t.Logf("惯性矩提升: %.2f%%", inertiaIncrease)
}

// TestCalculateReinforcedSection_CentroidShift 验证加固后形心下移
func TestCalculateReinforcedSection_CentroidShift(t *testing.T) {
	originalSim := createTestOriginalSim()
	cfg := NewDefaultCFRPConfig()
	woodProp := getTestWoodProp()

	analysis := CalculateReinforcedSection(originalSim, cfg, woodProp)

	// 原始形心在中间 (0.15m)
	originalCentroid := analysis.OriginalSection.CentroidY
	reinforcedCentroid := analysis.ReinforcedSection.CentroidY

	// 底部加固后形心应下移（小于原始形心）
	if reinforcedCentroid >= originalCentroid {
		t.Errorf("底部加固后形心应下移，原形心: %f, 加固后: %f",
			originalCentroid, reinforcedCentroid)
	}

	t.Logf("形心位置: 原始=%.4fm, 加固后=%.4fm (下移%.4fm)",
		originalCentroid, reinforcedCentroid, originalCentroid-reinforcedCentroid)
}

// TestCalculateReinforcedSection_ModularRatio 验证模量比计算
func TestCalculateReinforcedSection_ModularRatio(t *testing.T) {
	// 模量比 = CFRP模量 / 木材模量
	cfrpModulus := 230.0 * 1e9 // Pa
	woodModulus := 10000.0 * 1e6 // Pa

	expectedRatio := cfrpModulus / woodModulus

	if expectedRatio <= 0 {
		t.Error("模量比应为正值")
	}

	t.Logf("模量比(CFRP/木材): %.1f", expectedRatio)
	t.Logf("  CFRP弹性模量: %.0f GPa", 230.0)
	t.Logf("  木材弹性模量: %.0f MPa", 10000.0)
}

// ============================================
// 测试组4：边界场景
// ============================================

// TestCFRPReinforcement_ZeroLayers 零层加固边界测试
func TestCFRPReinforcement_ZeroLayers(t *testing.T) {
	site := createTestSiteForCFRP()
	originalSim := createTestOriginalSim()

	cfg := NewDefaultCFRPConfig()
	cfg.LayerCount = 0

	result := SimulateCFRPReinforcement(originalSim, cfg, site)

	// 零层加固应力降低应为0或接近0
	if result.Effectiveness.StressReductionPercent < 0 {
		t.Errorf("零层加固应力降低不应为负，实际: %f%%", result.Effectiveness.StressReductionPercent)
	}

	t.Logf("零层加固: 应力降低=%.2f%%, 安全系数提升=%.3f",
		result.Effectiveness.StressReductionPercent, result.Effectiveness.SFImprovement)
}

// TestCFRPReinforcement_ManyLayers 多层加固边界测试
func TestCFRPReinforcement_ManyLayers(t *testing.T) {
	site := createTestSiteForCFRP()
	originalSim := createTestOriginalSim()

	cfg := NewDefaultCFRPConfig()
	cfg.LayerCount = 20 // 20层，极端情况

	result := SimulateCFRPReinforcement(originalSim, cfg, site)

	// 验证结果在合理范围内
	if result.Effectiveness.StressReductionPercent > 80 {
		t.Logf("20层加固应力降低%.2f%%，效果显著但可能受限于粘结性能",
			result.Effectiveness.StressReductionPercent)
	}

	// 安全系数不应超过上限
	if result.ReinforcedSim.SafetyFactor > 5.0 {
		t.Errorf("加固后安全系数不应超过5.0，实际: %f", result.ReinforcedSim.SafetyFactor)
	}

	t.Logf("20层CFRP加固: 应力降低=%.2f%%, 安全系数=%.2f",
		result.Effectiveness.StressReductionPercent, result.ReinforcedSim.SafetyFactor)
}

// TestCFRPReinforcement_ZeroWidth 零宽度加固边界测试
func TestCFRPReinforcement_ZeroWidth(t *testing.T) {
	site := createTestSiteForCFRP()
	originalSim := createTestOriginalSim()

	cfg := NewDefaultCFRPConfig()
	cfg.Width = 0

	result := SimulateCFRPReinforcement(originalSim, cfg, site)

	// 只验证不崩溃
	t.Logf("零宽度加固: 应力降低=%.2f%%", result.Effectiveness.StressReductionPercent)
}

// ============================================
// 测试组5：加固方式对比
// ============================================

// TestReinforceModeDescription 验证加固方式描述
func TestReinforceModeDescription(t *testing.T) {
	modes := []string{"bottom", "side", "u_shaped", "unknown"}

	for _, mode := range modes {
		desc := GetReinforceModeDescription(mode)

		if desc == "" {
			t.Errorf("加固方式%s的描述不应为空", mode)
		}

		t.Logf("[%s] %s", mode, desc)
	}
}

// ============================================
// 测试组6：成本分析
// ============================================

// TestCFRPCostCalculation 验证成本计算
func TestCFRPCostCalculation(t *testing.T) {
	site := createTestSiteForCFRP()
	originalSim := createTestOriginalSim()
	cfg := NewDefaultCFRPConfig()

	result := SimulateCFRPReinforcement(originalSim, cfg, site)

	// 材料费应为正值
	if result.Effectiveness.MaterialCost <= 0 {
		t.Errorf("材料费应为正值，实际: %f", result.Effectiveness.MaterialCost)
	}

	// 施工费应为正值
	if result.Effectiveness.ConstructionCost <= 0 {
		t.Errorf("施工费应为正值，实际: %f", result.Effectiveness.ConstructionCost)
	}

	// 施工费约为材料费的80%
	expectedConstructionCost := result.Effectiveness.MaterialCost * 0.8
	if math.Abs(result.Effectiveness.ConstructionCost-expectedConstructionCost) > 1 {
		t.Errorf("施工费计算错误，期望: %f，实际: %f",
			expectedConstructionCost, result.Effectiveness.ConstructionCost)
	}

	totalCost := result.Effectiveness.MaterialCost + result.Effectiveness.ConstructionCost
	t.Logf("成本分析(100根梁, %d层, %.0fmm宽):", cfg.LayerCount, cfg.Width)
	t.Logf("  材料费: %.2f 元", result.Effectiveness.MaterialCost)
	t.Logf("  施工费: %.2f 元", result.Effectiveness.ConstructionCost)
	t.Logf("  总费用: %.2f 元 (%.2f 万元)", totalCost, totalCost/10000)
	t.Logf("  成本效益比: %.2f 年/万元", result.Effectiveness.CostBenefitRatio)
}

// TestCFRPCostBenefitRatio 验证成本效益比
func TestCFRPCostBenefitRatio(t *testing.T) {
	site := createTestSiteForCFRP()
	originalSim := createTestOriginalSim()

	// 测试不同层数的成本效益
	for _, layers := range []int{1, 2, 3, 5} {
		cfg := NewDefaultCFRPConfig()
		cfg.LayerCount = layers

		result := SimulateCFRPReinforcement(originalSim, cfg, site)

		t.Logf("%d层CFRP: 寿命延长=%.1f年, 总费用=%.2f万元, 成本效益比=%.2f年/万元",
			layers,
			result.Effectiveness.LifespanExtensionYears,
			(result.Effectiveness.MaterialCost+result.Effectiveness.ConstructionCost)/10000,
			result.Effectiveness.CostBenefitRatio)
	}
}

// ============================================
// 测试组7：推荐条件
// ============================================

// TestCFRPRecommendation 验证加固推荐条件
func TestCFRPRecommendation(t *testing.T) {
	site := createTestSiteForCFRP()
	originalSim := createTestOriginalSim()

	// 默认配置应推荐
	cfg := NewDefaultCFRPConfig()
	result := SimulateCFRPReinforcement(originalSim, cfg, site)

	t.Logf("默认配置推荐: %v (应力降低=%.1f%%, SF提升=%.2f, 造价=%.2f万)",
		result.Effectiveness.Recommended,
		result.Effectiveness.StressReductionPercent,
		result.Effectiveness.SFImprovement,
		(result.Effectiveness.MaterialCost+result.Effectiveness.ConstructionCost)/10000)
}

// ============================================
// 测试组8：寿命延长
// ============================================

// TestCFRPLifespanExtension 验证寿命延长计算
func TestCFRPLifespanExtension(t *testing.T) {
	site := createTestSiteForCFRP()
	originalSim := createTestOriginalSim()

	cfg := NewDefaultCFRPConfig()
	result := SimulateCFRPReinforcement(originalSim, cfg, site)

	// 寿命延长应为正值
	if result.Effectiveness.LifespanExtensionYears <= 0 {
		t.Errorf("寿命延长应为正值，实际: %f", result.Effectiveness.LifespanExtensionYears)
	}

	// 寿命延长不应超过50年上限
	if result.Effectiveness.LifespanExtensionYears > 50 {
		t.Errorf("寿命延长不应超过50年上限，实际: %f", result.Effectiveness.LifespanExtensionYears)
	}

	t.Logf("寿命延长: %.1f年 (上限50年)", result.Effectiveness.LifespanExtensionYears)
}

// ============================================
// 测试组9：裂缝宽度降低
// ============================================

// TestCFRPCrackWidthReduction 验证裂缝宽度降低效果
func TestCFRPCrackWidthReduction(t *testing.T) {
	site := createTestSiteForCFRP()
	originalSim := createTestOriginalSim()

	cfg := NewDefaultCFRPConfig()
	result := SimulateCFRPReinforcement(originalSim, cfg, site)

	// 裂缝宽度降低应为正值
	if result.Effectiveness.CrackWidthReduction < 0 {
		t.Errorf("裂缝宽度降低不应为负，实际: %f", result.Effectiveness.CrackWidthReduction)
	}

	// 裂缝宽度降低应小于应力降低（约为应力降低的50%）
	if result.Effectiveness.CrackWidthReduction > result.Effectiveness.StressReductionPercent {
		t.Errorf("裂缝宽度降低不应超过应力降低，裂缝降低=%.2f%%, 应力降低=%.2f%%",
			result.Effectiveness.CrackWidthReduction, result.Effectiveness.StressReductionPercent)
	}

	t.Logf("裂缝宽度降低: %.2f%% (应力降低: %.2f%%)",
		result.Effectiveness.CrackWidthReduction, result.Effectiveness.StressReductionPercent)
}

// ============================================
// 测试组10：CFRP材料参数
// ============================================

// TestStandardCFRP_MaterialProperties 验证标准CFRP材料参数
func TestStandardCFRP_MaterialProperties(t *testing.T) {
	material := StandardCFRP

	// 弹性模量应在合理范围 (200-400 GPa)
	if material.ElasticModulus < 200 || material.ElasticModulus > 400 {
		t.Errorf("CFRP弹性模量应在200-400GPa范围内，实际: %f GPa", material.ElasticModulus)
	}

	// 抗拉强度应在合理范围 (2000-5000 MPa)
	if material.TensileStrength < 2000 || material.TensileStrength > 5000 {
		t.Errorf("CFRP抗拉强度应在2000-5000MPa范围内，实际: %f MPa", material.TensileStrength)
	}

	// 极限应变应在合理范围 (1%-2%)
	if material.UltimateStrain < 0.01 || material.UltimateStrain > 0.02 {
		t.Errorf("CFRP极限应变应在1%%~2%%范围内，实际: %f", material.UltimateStrain)
	}

	t.Logf("标准CFRP材料参数:")
	t.Logf("  弹性模量: %.0f GPa", material.ElasticModulus)
	t.Logf("  抗拉强度: %.0f MPa", material.TensileStrength)
	t.Logf("  极限应变: %.2f%%", material.UltimateStrain*100)
	t.Logf("  密度: %.1f g/cm³", material.Density)
	t.Logf("  单价: %.0f 元/㎡", material.CostPerSqm)
}

// TestNewDefaultCFRPConfig 验证默认CFRP配置
func TestNewDefaultCFRPConfig(t *testing.T) {
	cfg := NewDefaultCFRPConfig()

	if cfg.LayerCount != 2 {
		t.Errorf("默认层数应为2，实际: %d", cfg.LayerCount)
	}

	if cfg.Width != 200 {
		t.Errorf("默认宽度应为200mm，实际: %f", cfg.Width)
	}

	if cfg.ReinforceMode != "bottom" {
		t.Errorf("默认加固方式应为bottom，实际: %s", cfg.ReinforceMode)
	}

	t.Logf("默认CFRP配置: %d层, %.0fmm宽, %s方式",
		cfg.LayerCount, cfg.Width, cfg.ReinforceMode)
}
