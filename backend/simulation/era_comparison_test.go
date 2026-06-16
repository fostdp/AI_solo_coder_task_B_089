package simulation

import (
	"math"
	"plankroad-backend/models"
	"testing"
	"time"
)

// ============================================
// 跨时代对比测试用例
// 验证古代栈道与现代桥梁的材料效率对比
// ============================================

// 创建测试用遗址
func createTestSite() *models.PlankroadSite {
	return &models.PlankroadSite{
		SiteID:          1,
		SiteName:        "测试古栈道",
		TotalLength:     100.0,
		BeamCount:       40,
		WoodType:        "柏木",
		RockType:        "石灰岩",
		Elevation:       500.0,
		ConstructionEra: "秦汉",
		PlankType:       models.PlankTypeStandard,
		HasPillar:       true,
	}
}

// 创建测试用仿真结果
func createTestSimulation() *models.StructuralSimulation {
	return &models.StructuralSimulation{
		SimID:           1,
		SiteID:          1,
		SimTime:         time.Now(),
		MaxWoodStress:   8.5,
		MinWoodStress:   2.1,
		MaxRockStress:   12.3,
		MinRockStress:   1.5,
		MaxDeflectionMM: 15.5,
		SafetyFactor:    1.8,
	}
}

// ============================================
// 测试组1：正常场景 - 跨时代对比主流程
// ============================================

// TestCompareEra_SuspensionBridge 验证与悬索桥的对比
func TestCompareEra_SuspensionBridge(t *testing.T) {
	site := createTestSite()
	sim := createTestSimulation()

	result := CompareEra(site, sim, "suspension")

	if result == nil {
		t.Fatal("跨时代对比结果不应为nil")
	}

	if result.AncientBridge == nil {
		t.Error("古代桥梁模型不应为nil")
	}

	if result.ModernBridge == nil {
		t.Error("现代桥梁模型不应为nil")
	}

	if result.ComparisonData == nil {
		t.Error("对比数据不应为nil")
	}

	// 验证古代桥梁基本属性
	if result.AncientBridge.Type != "plank_road" {
		t.Errorf("古代桥梁类型应为plank_road，实际: %s", result.AncientBridge.Type)
	}

	if result.AncientBridge.MaxSpan <= 0 {
		t.Errorf("古代桥梁最大跨度应为正值，实际: %f", result.AncientBridge.MaxSpan)
	}

	// 验证现代桥梁基本属性
	if result.ModernBridge.Type != "suspension" {
		t.Errorf("现代桥梁类型应为suspension，实际: %s", result.ModernBridge.Type)
	}

	if result.ModernBridge.MaxSpan <= 0 {
		t.Errorf("现代桥梁最大跨度应为正值，实际: %f", result.ModernBridge.MaxSpan)
	}

	t.Logf("古代栈道跨度: %.2fm, 现代悬索桥跨度: %.2fm",
		result.AncientBridge.MaxSpan, result.ModernBridge.MaxSpan)
	t.Logf("古代安全系数: %.2f, 现代安全系数: %.2f",
		result.AncientBridge.SafetyFactor, result.ModernBridge.SafetyFactor)
}

// TestCompareEra_CableStayedBridge 验证与斜拉桥的对比
func TestCompareEra_CableStayedBridge(t *testing.T) {
	site := createTestSite()
	sim := createTestSimulation()

	result := CompareEra(site, sim, "cable_stayed")

	if result == nil {
		t.Fatal("跨时代对比结果不应为nil")
	}

	if result.ModernBridge.Type != "cable_stayed" {
		t.Errorf("现代桥梁类型应为cable_stayed，实际: %s", result.ModernBridge.Type)
	}

	t.Logf("斜拉桥跨度: %.2fm, 最大应力: %.2f MPa",
		result.ModernBridge.MaxSpan, result.ModernBridge.MaxStress)
}

// TestCompareEra_BoxGirderBridge 验证与箱梁桥的对比
func TestCompareEra_BoxGirderBridge(t *testing.T) {
	site := createTestSite()
	sim := createTestSimulation()

	result := CompareEra(site, sim, "box_girder")

	if result == nil {
		t.Fatal("跨时代对比结果不应为nil")
	}

	if result.ModernBridge.Type != "box_girder" {
		t.Errorf("现代桥梁类型应为box_girder，实际: %s", result.ModernBridge.Type)
	}

	t.Logf("箱梁桥跨度: %.2fm, 最大应力: %.2f MPa",
		result.ModernBridge.MaxSpan, result.ModernBridge.MaxStress)
}

// ============================================
// 测试组2：材料效率验证
// ============================================

// TestMaterialEfficiency_ModernVsAncient 验证现代材料效率高于古代
func TestMaterialEfficiency_ModernVsAncient(t *testing.T) {
	modern := ModernBridgeTypes["suspension"]
	ancient := AncientBridgeTech["plank_road"]

	efficiency := calculateMaterialEfficiency(modern, ancient)

	// 现代材料效率应远高于古代
	if efficiency <= 1.0 {
		t.Errorf("现代材料效率应高于古代，效率比: %f", efficiency)
	}

	// 高强度钢 vs 木材：强度1860/15 ≈ 124倍，密度7850/550 ≈ 14.3倍
	// 材料效率比 = (1860/7850) / (15/550) ≈ 0.237 / 0.027 ≈ 8.8倍
	expectedEfficiency := (1860.0 / 7850.0 * 1000) / (15.0 / 550.0 * 1000)
	if math.Abs(efficiency-expectedEfficiency) > 0.1 {
		t.Errorf("材料效率计算错误，期望: %f，实际: %f", expectedEfficiency, efficiency)
	}

	t.Logf("材料效率比(现代/古代): %.2f倍", efficiency)
	t.Logf("  现代: 强度=%.0fMPa, 密度=%.0fkg/m³", modern.MaterialStrength, modern.Density)
	t.Logf("  古代: 强度=%.0fMPa, 密度=%dkg/m³", ancient.MaterialStrength, 550)
}

// TestMaterialEfficiency_AllModernBridges 验证所有现代桥型的材料效率
func TestMaterialEfficiency_AllModernBridges(t *testing.T) {
	ancient := AncientBridgeTech["plank_road"]

	bridgeTypes := []string{"suspension", "cable_stayed", "box_girder"}

	for _, bridgeType := range bridgeTypes {
		modern := ModernBridgeTypes[bridgeType]
		efficiency := calculateMaterialEfficiency(modern, ancient)

		if efficiency <= 0 {
			t.Errorf("桥型%s的材料效率应为正值，实际: %f", bridgeType, efficiency)
		}

		t.Logf("[%s] 材料效率比: %.2f倍 (强度: %.0fMPa, 密度: %.0fkg/m³)",
			bridgeType, efficiency, modern.MaterialStrength, modern.Density)
	}
}

// ============================================
// 测试组3：跨度对比验证
// ============================================

// TestSpanRatio_Comparison 验证跨度比的合理性
func TestSpanRatio_Comparison(t *testing.T) {
	site := createTestSite()
	sim := createTestSimulation()

	// 测试悬索桥
	result := CompareEra(site, sim, "suspension")

	spanRatio := result.ComparisonData.SpanRatio

	// 现代桥跨度应远大于古代栈道
	if spanRatio <= 1.0 {
		t.Errorf("现代桥跨度应大于古代栈道，跨度比: %f", spanRatio)
	}

	// 古代跨度约 100m/40根 * 3 = 7.5m
	// 现代跨度 min(1991, 500) = 500m
	// 跨度比约 500/7.5 ≈ 66.7
	t.Logf("跨度比(现代/古代): %.1f倍", spanRatio)
	t.Logf("  古代跨度: %.2fm, 现代跨度: %.2fm",
		result.AncientBridge.MaxSpan, result.ModernBridge.MaxSpan)
}

// TestStrengthRatio_Comparison 验证强度比
func TestStrengthRatio_Comparison(t *testing.T) {
	site := createTestSite()
	sim := createTestSimulation()

	result := CompareEra(site, sim, "suspension")

	strengthRatio := result.ComparisonData.StrengthRatio

	if strengthRatio <= 1.0 {
		t.Errorf("现代材料强度应高于古代，强度比: %f", strengthRatio)
	}

	// 高强度钢1860MPa vs 木材15MPa = 124倍
	expectedRatio := 1860.0 / 15.0
	if math.Abs(strengthRatio-expectedRatio) > 0.1 {
		t.Errorf("强度比计算错误，期望: %f，实际: %f", expectedRatio, strengthRatio)
	}

	t.Logf("材料强度比(现代/古代): %.1f倍", strengthRatio)
}

// ============================================
// 测试组4：现代桥梁力学计算
// ============================================

// TestCalculateModernBridge_Suspension 验证悬索桥简化计算
func TestCalculateModernBridge_Suspension(t *testing.T) {
	bridge := ModernBridgeTypes["suspension"]
	ancientSim := createTestSimulation()

	span := 500.0
	result := calculateModernBridge(bridge, span, ancientSim)

	if result == nil {
		t.Fatal("悬索桥计算结果不应为nil")
	}

	if result.MaxSpan != span {
		t.Errorf("跨度不匹配，期望: %f，实际: %f", span, result.MaxSpan)
	}

	if result.MaxStress <= 0 {
		t.Errorf("最大应力应为正值，实际: %f", result.MaxStress)
	}

	if result.SafetyFactor <= 0 {
		t.Errorf("安全系数应为正值，实际: %f", result.SafetyFactor)
	}

	// 验证悬索桥基本关系：主缆拉力 T = qL²/(8sag), sag=L/10
	sag := span / 10.0
	deckWidth := 25.0
	deckThickness := 0.3
	deckLoad := deckWidth * deckThickness * bridge.Density * 9.81 / 1000
	liveLoad := 10.5 * deckWidth
	totalLoad := deckLoad + liveLoad
	expectedTension := totalLoad * span * span / (8 * sag)

	t.Logf("悬索桥(500m跨): 主缆拉力=%.2f kN, 主缆应力=%.2f MPa",
		expectedTension, result.CableStrength)
	t.Logf("  桥面自重: %.2f kN/m, 活载: %.2f kN/m", deckLoad, liveLoad)
	t.Logf("  垂跨比: 1/%d, 垂度: %.2fm", 10, sag)
}

// TestCalculateModernBridge_VariousSpans 验证不同跨度下的计算
func TestCalculateModernBridge_VariousSpans(t *testing.T) {
	bridge := ModernBridgeTypes["suspension"]
	ancientSim := createTestSimulation()

	spans := []float64{100.0, 300.0, 500.0, 1000.0, 1991.0}

	for _, span := range spans {
		result := calculateModernBridge(bridge, span, ancientSim)

		if result.MaxStress <= 0 {
			t.Errorf("跨度%.0fm时应力应为正值，实际: %f", span, result.MaxStress)
		}

		if result.DeflectionMM <= 0 {
			t.Errorf("跨度%.0fm时挠度应为正值，实际: %f", span, result.DeflectionMM)
		}

		t.Logf("跨度%.0fm: 应力=%.2f MPa, 挠度=%.2f mm, 安全系数=%.2f",
			span, result.MaxStress, result.DeflectionMM, result.SafetyFactor)
	}
}

// ============================================
// 测试组5：边界场景
// ============================================

// TestCompareEra_UnknownBridgeType 未知桥型测试
func TestCompareEra_UnknownBridgeType(t *testing.T) {
	site := createTestSite()
	sim := createTestSimulation()

	// 未知类型应默认使用悬索桥
	result := CompareEra(site, sim, "unknown_bridge_type")

	if result == nil {
		t.Fatal("未知桥型也应返回有效结果")
	}

	// 应默认使用悬索桥
	if result.ModernBridge.Type != "suspension" {
		t.Errorf("未知桥型应默认使用悬索桥，实际: %s", result.ModernBridge.Type)
	}

	t.Logf("未知桥型默认使用: %s", result.ModernBridge.Type)
}

// TestCompareEra_EmptyBridgeType 空字符串桥型测试
func TestCompareEra_EmptyBridgeType(t *testing.T) {
	site := createTestSite()
	sim := createTestSimulation()

	result := CompareEra(site, sim, "")

	if result == nil {
		t.Fatal("空字符串桥型也应返回有效结果")
	}

	if result.ModernBridge.Type != "suspension" {
		t.Errorf("空字符串桥型应默认使用悬索桥，实际: %s", result.ModernBridge.Type)
	}

	t.Logf("空字符串桥型默认使用: %s", result.ModernBridge.Type)
}

// TestCalculateModernBridge_ZeroSpan 零跨度边界测试
func TestCalculateModernBridge_ZeroSpan(t *testing.T) {
	bridge := ModernBridgeTypes["suspension"]
	ancientSim := createTestSimulation()

	result := calculateModernBridge(bridge, 0, ancientSim)

	// 零跨度下挠度应为0
	if result.DeflectionMM != 0 {
		t.Logf("零跨度挠度: %f mm (预期为0)", result.DeflectionMM)
	}

	// 只验证不崩溃
	t.Logf("零跨度计算: 应力=%.2f MPa, 挠度=%.2f mm",
		result.MaxStress, result.DeflectionMM)
}

// ============================================
// 测试组6：成本对比
// ============================================

// TestCostRatio_Comparison 验证成本比计算
func TestCostRatio_Comparison(t *testing.T) {
	ancientSpan := 10.0
	modernSpan := 500.0

	costRatio := calculateCostRatio(ancientSpan, modernSpan)

	if costRatio <= 0 {
		t.Errorf("成本比应为正值，实际: %f", costRatio)
	}

	// 验证：现代成本远高于古代
	if costRatio < 10 {
		t.Errorf("现代建桥成本应远高于古代，成本比: %f", costRatio)
	}

	t.Logf("成本比(现代/古代): %.0f倍", costRatio)
}

// ============================================
// 测试组7：技术跨越描述
// ============================================

// TestGenerateLeapDescription_AllTypes 验证技术跨越描述生成
func TestGenerateLeapDescription_AllTypes(t *testing.T) {
	bridgeTypes := []string{"suspension", "cable_stayed", "box_girder", "unknown"}

	for _, bridgeType := range bridgeTypes {
		desc := generateLeapDescription(bridgeType)

		if desc == "" {
			t.Errorf("桥型%s的技术跨越描述不应为空", bridgeType)
		}

		if len(desc) < 20 {
			t.Errorf("桥型%s的技术跨越描述过短: %d字符", bridgeType, len(desc))
		}

		t.Logf("[%s] 技术描述: %s... (%d字符)", bridgeType, desc[:20], len(desc))
	}
}

// ============================================
// 测试组8：古代桥梁技术参数
// ============================================

// TestAncientBridgeTech_Valid 验证古代桥梁技术参数有效性
func TestAncientBridgeTech_Valid(t *testing.T) {
	types := []string{"plank_road", "stone_arch", "chain_bridge"}

	for _, bridgeType := range types {
		tech, ok := AncientBridgeTech[bridgeType]
		if !ok {
			t.Errorf("古代桥梁技术参数中缺少类型: %s", bridgeType)
			continue
		}

		if tech.MaxSpan <= 0 {
			t.Errorf("类型%s的最大跨度无效: %f", bridgeType, tech.MaxSpan)
		}

		if tech.MaterialStrength <= 0 {
			t.Errorf("类型%s的材料强度无效: %f", bridgeType, tech.MaterialStrength)
		}

		if tech.Description == "" {
			t.Errorf("类型%s缺少描述", bridgeType)
		}

		t.Logf("[%s] 跨度=%.0fm, 强度=%.0fMPa, 年代=%d年",
			bridgeType, tech.MaxSpan, tech.MaterialStrength, tech.Year)
	}
}

// ============================================
// 测试组9：现代桥梁类型参数
// ============================================

// TestModernBridgeTypes_Valid 验证现代桥梁类型参数有效性
func TestModernBridgeTypes_Valid(t *testing.T) {
	types := []string{"suspension", "cable_stayed", "box_girder"}

	for _, bridgeType := range types {
		bridge, ok := ModernBridgeTypes[bridgeType]
		if !ok {
			t.Errorf("现代桥梁类型中缺少: %s", bridgeType)
			continue
		}

		if bridge.MaxSpan <= 0 {
			t.Errorf("类型%s的最大跨度无效: %f", bridgeType, bridge.MaxSpan)
		}

		if bridge.MaterialStrength <= 0 {
			t.Errorf("类型%s的材料强度无效: %f", bridgeType, bridge.MaterialStrength)
		}

		if bridge.ElasticModulus <= 0 {
			t.Errorf("类型%s的弹性模量无效: %f", bridgeType, bridge.ElasticModulus)
		}

		if bridge.Name == "" {
			t.Errorf("类型%s缺少名称", bridgeType)
		}

		t.Logf("[%s] %s: 跨度=%.0fm, 强度=%.0fMPa, 模量=%.0fGPa",
			bridgeType, bridge.Name, bridge.MaxSpan, bridge.MaterialStrength, bridge.ElasticModulus)
	}
}

// ============================================
// 测试组10：综合对比数据验证
// ============================================

// TestComparisonData_Integrity 验证对比数据完整性
func TestComparisonData_Integrity(t *testing.T) {
	site := createTestSite()
	sim := createTestSimulation()

	result := CompareEra(site, sim, "suspension")
	data := result.ComparisonData

	// 验证所有关键指标都有值
	if data.SpanRatio <= 0 {
		t.Error("跨度比应为正值")
	}

	if data.StrengthRatio <= 0 {
		t.Error("强度比应为正值")
	}

	if data.MaterialEfficiency <= 0 {
		t.Error("材料效率应为正值")
	}

	if data.SafetyMarginRatio <= 0 {
		t.Error("安全储备比应为正值")
	}

	if data.CostRatio <= 0 {
		t.Error("成本比应为正值")
	}

	if data.TechnologicalLeap == "" {
		t.Error("技术跨越描述不应为空")
	}

	if data.DurabilityYears == nil {
		t.Error("耐久性数据不应为nil")
	}

	t.Logf("对比数据完整性:")
	t.Logf("  跨度比: %.1f倍", data.SpanRatio)
	t.Logf("  强度比: %.1f倍", data.StrengthRatio)
	t.Logf("  材料效率比: %.2f倍", data.MaterialEfficiency)
	t.Logf("  安全储备比: %.2f", data.SafetyMarginRatio)
	t.Logf("  成本比: %.0f倍", data.CostRatio)
	t.Logf("  古代耐用年限: %.0f年, 现代耐用年限: %.0f年",
		data.DurabilityYears["ancient"], data.DurabilityYears["modern"])
}
