package era_comparator_test

import (
	"math"
	"testing"

	"plankroad-backend/models"
	"plankroad-backend/pkg/era_comparator"
)

func createTestPlankroadSite() *models.PlankroadSite {
	return &models.PlankroadSite{
		SiteID:      1,
		SiteName:    "测试古栈道遗址",
		Region:      "川陕古道",
		TotalLength: 30.0,
		BeamCount:   10,
		RockType:    "花岗岩",
		WoodType:    "柏木",
		PlankType:   "standard",
	}
}

func createTestAncientSimulation() *models.StructuralSimulation {
	return &models.StructuralSimulation{
		MaxWoodStress:   8.5,
		MaxRockStress:   12.0,
		MaxDeflectionMM: 15.0,
		SafetyFactor:    1.76,
		Converged:       true,
	}
}

func TestCompareEra(t *testing.T) {
	site := createTestPlankroadSite()
	ancientSim := createTestAncientSimulation()

	bridgeTypes := []string{"suspension", "cable_stayed", "box_girder"}
	expectedAncientSpan := site.TotalLength / float64(site.BeamCount) * 3.0

	for _, bridgeType := range bridgeTypes {
		t.Run(bridgeType, func(t *testing.T) {
			result := era_comparator.CompareEra(site, ancientSim, bridgeType)

			if result == nil {
				t.Fatalf("CompareEra 返回 nil")
			}

			if result.AncientBridge == nil {
				t.Errorf("AncientBridge 为 nil")
			} else {
				if result.AncientBridge.Type != "plank_road" {
					t.Errorf("古代桥梁类型错误，期望 plank_road，实际 %s", result.AncientBridge.Type)
				}
				if math.Abs(result.AncientBridge.MaxSpan-expectedAncientSpan) > 0.001 {
					t.Errorf("古代跨度计算错误，期望 %.2f，实际 %.2f", expectedAncientSpan, result.AncientBridge.MaxSpan)
				}
				if result.AncientBridge.SafetyFactor != ancientSim.SafetyFactor {
					t.Errorf("古代安全系数错误，期望 %.2f，实际 %.2f", ancientSim.SafetyFactor, result.AncientBridge.SafetyFactor)
				}
			}

			if result.ModernBridge == nil {
				t.Errorf("ModernBridge 为 nil")
			} else {
				if result.ModernBridge.Type != bridgeType {
					t.Errorf("现代桥梁类型错误，期望 %s，实际 %s", bridgeType, result.ModernBridge.Type)
				}
				if result.ModernBridge.MaxSpan <= 0 || result.ModernBridge.MaxSpan > 500 {
					t.Errorf("现代跨度 %.2f 超出合理范围 (0, 500]", result.ModernBridge.MaxSpan)
				}
				if result.ModernBridge.SafetyFactor < 1.3 || result.ModernBridge.SafetyFactor > 2.8 {
					t.Errorf("现代安全系数 %.2f 超出合理范围 [1.3, 2.8]", result.ModernBridge.SafetyFactor)
				}
			}

			if result.ComparisonData == nil {
				t.Errorf("ComparisonData 为 nil")
			} else {
				expectedSpanRatio := result.Span / expectedAncientSpan
				if math.Abs(result.ComparisonData.SpanRatio-expectedSpanRatio) > 0.001 {
					t.Errorf("跨度比计算错误，期望 %.2f，实际 %.2f", expectedSpanRatio, result.ComparisonData.SpanRatio)
				}
				if result.ComparisonData.SpanRatio <= 1 {
					t.Errorf("跨度比 %.2f 应大于 1", result.ComparisonData.SpanRatio)
				}
				if result.ComparisonData.StrengthRatio <= 1 {
					t.Errorf("强度比 %.2f 应大于 1", result.ComparisonData.StrengthRatio)
				}
				if result.ComparisonData.MaterialEfficiency <= 0 {
					t.Errorf("材料效率 %.2f 应为正数", result.ComparisonData.MaterialEfficiency)
				}
				if result.ComparisonData.SafetyMarginRatio <= 0 {
					t.Errorf("安全储备比 %.2f 应为正数", result.ComparisonData.SafetyMarginRatio)
				}
				if result.ComparisonData.CostRatio <= 0 {
					t.Errorf("成本比 %.2f 应为正数", result.ComparisonData.CostRatio)
				}
				if result.ComparisonData.TechnologicalLeap == "" {
					t.Errorf("技术跨越描述为空")
				}
			}
		})
	}
}

func TestCompareEra_DefaultBridgeType(t *testing.T) {
	site := createTestPlankroadSite()
	ancientSim := createTestAncientSimulation()

	result := era_comparator.CompareEra(site, ancientSim, "invalid_type")

	if result.ModernBridge.Type != "suspension" {
		t.Errorf("无效桥型时应默认使用 suspension，实际 %s", result.ModernBridge.Type)
	}
}

func TestCompareAllBridges(t *testing.T) {
	site := createTestPlankroadSite()
	ancientSim := createTestAncientSimulation()

	results := era_comparator.CompareAllBridges(site, ancientSim)

	if len(results) != 3 {
		t.Errorf("期望 3 种桥型结果，实际 %d", len(results))
	}

	expectedTypes := map[string]bool{
		"suspension":   false,
		"cable_stayed": false,
		"box_girder":   false,
	}

	for bridgeType, result := range results {
		if _, ok := expectedTypes[bridgeType]; !ok {
			t.Errorf("意外的桥型: %s", bridgeType)
			continue
		}
		expectedTypes[bridgeType] = true

		if result == nil {
			t.Errorf("%s 结果为 nil", bridgeType)
			continue
		}

		if result.Type != bridgeType {
			t.Errorf("%s 类型不匹配，实际 %s", bridgeType, result.Type)
		}

		if result.MaxSpan <= 0 || result.MaxSpan > 500 {
			t.Errorf("%s 跨度 %.2f 超出合理范围", bridgeType, result.MaxSpan)
		}

		if result.SafetyFactor < 1.3 || result.SafetyFactor > 2.8 {
			t.Errorf("%s 安全系数 %.2f 超出合理范围", bridgeType, result.SafetyFactor)
		}

		if result.DeflectionMM <= 0 {
			t.Errorf("%s 挠度 %.2f 应为正数", bridgeType, result.DeflectionMM)
		}
	}

	for bridgeType, found := range expectedTypes {
		if !found {
			t.Errorf("缺少桥型结果: %s", bridgeType)
		}
	}
}

func TestGetMaterialEfficiencyTrend(t *testing.T) {
	trend := era_comparator.GetMaterialEfficiencyTrend()

	if len(trend) != 6 {
		t.Errorf("期望 6 个时代数据，实际 %d", len(trend))
	}

	expectedEras := []string{"古栈道", "石拱桥", "铁索桥", "钢箱梁桥", "预应力混凝土桥", "现代悬索桥"}
	for i, era := range expectedEras {
		if trend[i].Era != era {
			t.Errorf("第 %d 个时代名称错误，期望 %s，实际 %s", i, era, trend[i].Era)
		}
		if trend[i].Efficiency <= 0 {
			t.Errorf("%s 效率 %.2f 应为正数", era, trend[i].Efficiency)
		}
	}

	if trend[0].Year != -300 {
		t.Errorf("古栈道年份错误，期望 -300，实际 %d", trend[0].Year)
	}

	if trend[5].Year != 2020 {
		t.Errorf("现代悬索桥年份错误，期望 2020，实际 %d", trend[5].Year)
	}

	expectedAncientEff := 15.0 / 550 * 1000
	if math.Abs(trend[0].Efficiency-expectedAncientEff) > 0.001 {
		t.Errorf("古栈道效率计算错误，期望 %.4f，实际 %.4f", expectedAncientEff, trend[0].Efficiency)
	}

	expectedModernEff := 1860.0 / 7850 * 1000
	if math.Abs(trend[5].Efficiency-expectedModernEff) > 0.001 {
		t.Errorf("现代悬索桥效率计算错误，期望 %.4f，实际 %.4f", expectedModernEff, trend[5].Efficiency)
	}

	for i := 1; i < len(trend); i++ {
		if trend[i].Year <= trend[i-1].Year {
			t.Errorf("年份应递增，第 %d 年 %d 不大于第 %d 年 %d", i, trend[i].Year, i-1, trend[i-1].Year)
		}
	}
}

func TestGetBridgeSpec(t *testing.T) {
	tests := []struct {
		name       string
		bridgeType string
		wantCode   string
		wantSFMin  float64
		wantSFMax  float64
	}{
		{
			name:       "悬索桥规范",
			bridgeType: "suspension",
			wantCode:   "JTG/T 3365-01-2020",
			wantSFMin:  1.6,
			wantSFMax:  2.5,
		},
		{
			name:       "斜拉桥规范",
			bridgeType: "cable_stayed",
			wantCode:   "JTG/T 3365-02-2020",
			wantSFMin:  1.8,
			wantSFMax:  2.8,
		},
		{
			name:       "箱梁桥规范",
			bridgeType: "box_girder",
			wantCode:   "JTG D60-2015",
			wantSFMin:  1.3,
			wantSFMax:  2.0,
		},
		{
			name:       "无效类型默认悬索桥",
			bridgeType: "invalid",
			wantCode:   "JTG/T 3365-01-2020",
			wantSFMin:  1.6,
			wantSFMax:  2.5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec := era_comparator.GetBridgeSpec(tt.bridgeType)

			if spec.Code != tt.wantCode {
				t.Errorf("规范编号错误，期望 %s，实际 %s", tt.wantCode, spec.Code)
			}

			if spec.SFMin != tt.wantSFMin {
				t.Errorf("最小安全系数错误，期望 %.1f，实际 %.1f", tt.wantSFMin, spec.SFMin)
			}

			if spec.SFMax != tt.wantSFMax {
				t.Errorf("最大安全系数错误，期望 %.1f，实际 %.1f", tt.wantSFMax, spec.SFMax)
			}

			if spec.SagSpanRatio < 0 || spec.SagSpanRatio > 0.2 {
				t.Errorf("垂跨比 %.3f 超出合理范围", spec.SagSpanRatio)
			}

			if spec.DeflectionLimitRatio < 500 || spec.DeflectionLimitRatio > 1200 {
				t.Errorf("挠度限制比 %.0f 超出合理范围", spec.DeflectionLimitRatio)
			}

			if spec.DeckWidth <= 0 {
				t.Errorf("桥面宽度 %.1f 应为正数", spec.DeckWidth)
			}
		})
	}
}

func TestCalculateSafetyMargin(t *testing.T) {
	suspensionSpec := era_comparator.GetBridgeSpec("suspension")
	cableStayedSpec := era_comparator.GetBridgeSpec("cable_stayed")
	boxGirderSpec := era_comparator.GetBridgeSpec("box_girder")

	tests := []struct {
		name             string
		materialStrength float64
		maxStress        float64
		spec             era_comparator.BridgeSpec
		expectedMin      float64
		expectedMax      float64
	}{
		{
			name:             "悬索桥正常工况",
			materialStrength: 1860,
			maxStress:        744,
			spec:             suspensionSpec,
			expectedMin:      1.6,
			expectedMax:      2.5,
		},
		{
			name:             "斜拉桥正常工况",
			materialStrength: 1770,
			maxStress:        708,
			spec:             cableStayedSpec,
			expectedMin:      1.8,
			expectedMax:      2.8,
		},
		{
			name:             "箱梁桥正常工况",
			materialStrength: 50,
			maxStress:        25,
			spec:             boxGirderSpec,
			expectedMin:      1.3,
			expectedMax:      2.0,
		},
		{
			name:             "应力极小触发上限",
			materialStrength: 1860,
			maxStress:        1,
			spec:             suspensionSpec,
			expectedMin:      2.5,
			expectedMax:      2.5,
		},
		{
			name:             "应力极接近材料强度触发下限",
			materialStrength: 1860,
			maxStress:        1800,
			spec:             suspensionSpec,
			expectedMin:      1.6,
			expectedMax:      1.6,
		},
		{
			name:             "零应力默认值",
			materialStrength: 1860,
			maxStress:        0,
			spec:             suspensionSpec,
			expectedMin:      1.6,
			expectedMax:      2.5,
		},
		{
			name:             "负应力默认值",
			materialStrength: 1860,
			maxStress:        -10,
			spec:             suspensionSpec,
			expectedMin:      1.6,
			expectedMax:      2.5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			safetyMargin := era_comparator.CalculateSafetyMargin(tt.materialStrength, tt.maxStress, tt.spec)

			if safetyMargin < tt.expectedMin-0.001 || safetyMargin > tt.expectedMax+0.001 {
				t.Errorf("安全储备 %.4f 超出范围 [%.1f, %.1f]", safetyMargin, tt.expectedMin, tt.expectedMax)
			}

			expected := tt.materialStrength / math.Max(tt.maxStress, 1)
			if expected >= tt.spec.SFMin && expected <= tt.spec.SFMax {
				if math.Abs(safetyMargin-expected) > 0.001 {
					t.Errorf("安全储备计算错误，期望 %.4f，实际 %.4f", expected, safetyMargin)
				}
			}
		})
	}
}

func TestGenerateLeapDescription(t *testing.T) {
	tests := []struct {
		name       string
		bridgeType string
		contains   []string
		notEmpty   bool
	}{
		{
			name:       "悬索桥描述",
			bridgeType: "suspension",
			contains:   []string{"钢索", "660倍", "124倍", "2300年", "高强度钢"},
			notEmpty:   true,
		},
		{
			name:       "斜拉桥描述",
			bridgeType: "cable_stayed",
			contains:   []string{"斜拉桥", "斜拉索", "结构力学"},
			notEmpty:   true,
		},
		{
			name:       "箱梁桥描述",
			bridgeType: "box_girder",
			contains:   []string{"预应力", "混凝土", "材料利用效率"},
			notEmpty:   true,
		},
		{
			name:       "默认描述",
			bridgeType: "unknown",
			contains:   []string{"2300年", "工程技术"},
			notEmpty:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			desc := era_comparator.GenerateLeapDescription(tt.bridgeType)

			if tt.notEmpty && desc == "" {
				t.Errorf("描述不应为空")
			}

			for _, keyword := range tt.contains {
				if !containsSubstring(desc, keyword) {
					t.Errorf("描述缺少关键词: %s", keyword)
				}
			}
		})
	}
}

func TestCalculateModernBridge(t *testing.T) {
	ancientSim := createTestAncientSimulation()

	tests := []struct {
		name       string
		bridgeType string
		span       float64
	}{
		{"悬索桥500米", "suspension", 500},
		{"斜拉桥500米", "cable_stayed", 500},
		{"箱梁桥300米", "box_girder", 300},
		{"悬索桥100米", "suspension", 100},
		{"箱梁桥100米", "box_girder", 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bridgeType := era_comparator.ModernBridgeTypes[tt.bridgeType]
			result := era_comparator.CalculateModernBridge(bridgeType, tt.span, ancientSim)

			if result == nil {
				t.Fatalf("CalculateModernBridge 返回 nil")
			}

			if result.Type != tt.bridgeType {
				t.Errorf("桥型错误，期望 %s，实际 %s", tt.bridgeType, result.Type)
			}

			if math.Abs(result.MaxSpan-tt.span) > 0.001 {
				t.Errorf("跨度错误，期望 %.0f，实际 %.0f", tt.span, result.MaxSpan)
			}

			if result.SafetyFactor < 1.3 || result.SafetyFactor > 2.8 {
				t.Errorf("安全系数 %.2f 超出合理范围", result.SafetyFactor)
			}

			if result.DeflectionMM <= 0 {
				t.Errorf("挠度 %.2f 应为正数", result.DeflectionMM)
			}

			if tt.bridgeType == "box_girder" {
				if result.CableStrength != 0 {
					t.Errorf("箱梁桥索力应为 0，实际 %.2f", result.CableStrength)
				}
				if result.DeckStrength <= 0 {
					t.Errorf("箱梁桥梁应力 %.2f 应为正数", result.DeckStrength)
				}
			} else {
				if result.CableStrength <= 0 {
					t.Errorf("%s 索力 %.2f 应为正数", tt.bridgeType, result.CableStrength)
				}
			}

			if result.MaxStress <= 0 {
				t.Errorf("最大应力 %.2f 应为正数", result.MaxStress)
			}
		})
	}
}

func TestCalculateModernBridge_ZeroSpan(t *testing.T) {
	ancientSim := createTestAncientSimulation()
	bridgeType := era_comparator.ModernBridgeTypes["suspension"]

	result := era_comparator.CalculateModernBridge(bridgeType, 0, ancientSim)

	if result.MaxSpan != 100 {
		t.Errorf("零跨度时应默认 100m，实际 %.0f", result.MaxSpan)
	}
}

func TestCalculateModernBridge_NegativeSpan(t *testing.T) {
	ancientSim := createTestAncientSimulation()
	bridgeType := era_comparator.ModernBridgeTypes["suspension"]

	result := era_comparator.CalculateModernBridge(bridgeType, -50, ancientSim)

	if result.MaxSpan != 100 {
		t.Errorf("负跨度时应默认 100m，实际 %.0f", result.MaxSpan)
	}
}

func TestRatioCalculations(t *testing.T) {
	site := createTestPlankroadSite()
	ancientSim := createTestAncientSimulation()

	expectedAncientSpan := site.TotalLength / float64(site.BeamCount) * 3.0

	bridgeTypes := []string{"suspension", "cable_stayed", "box_girder"}
	for _, bridgeType := range bridgeTypes {
		t.Run(bridgeType+"_ratios", func(t *testing.T) {
			result := era_comparator.CompareEra(site, ancientSim, bridgeType)

			modernBridge := era_comparator.ModernBridgeTypes[bridgeType]
			ancientTech := era_comparator.AncientBridgeTechs["plank_road"]

			expectedStrengthRatio := modernBridge.MaterialStrength / ancientTech.MaterialStrength
			if math.Abs(result.ComparisonData.StrengthRatio-expectedStrengthRatio) > 0.001 {
				t.Errorf("强度比计算错误，期望 %.4f，实际 %.4f", expectedStrengthRatio, result.ComparisonData.StrengthRatio)
			}

			modernEff := modernBridge.MaterialStrength / modernBridge.Density * 1000
			ancientEff := ancientTech.MaterialStrength / 550 * 1000
			expectedEfficiency := modernEff / ancientEff
			if math.Abs(result.ComparisonData.MaterialEfficiency-expectedEfficiency) > 0.001 {
				t.Errorf("材料效率计算错误，期望 %.4f，实际 %.4f", expectedEfficiency, result.ComparisonData.MaterialEfficiency)
			}

			expectedSafetyRatio := result.ModernBridge.SafetyFactor / ancientSim.SafetyFactor
			if math.Abs(result.ComparisonData.SafetyMarginRatio-expectedSafetyRatio) > 0.001 {
				t.Errorf("安全储备比计算错误，期望 %.4f，实际 %.4f", expectedSafetyRatio, result.ComparisonData.SafetyMarginRatio)
			}

			ancientCost := 1000 * 50
			modernCost := 40000 * 25
			expectedCostRatio := float64(modernCost) / float64(ancientCost)
			if math.Abs(result.ComparisonData.CostRatio-expectedCostRatio) > 0.001 {
				t.Errorf("成本比计算错误，期望 %.4f，实际 %.4f", expectedCostRatio, result.ComparisonData.CostRatio)
			}

			if result.ComparisonData.SpanRatio <= 0 {
				t.Errorf("跨度比应为正数")
			}

			actualSpanRatio := result.Span / expectedAncientSpan
			if math.Abs(result.ComparisonData.SpanRatio-actualSpanRatio) > 0.001 {
				t.Errorf("跨度比计算错误，期望 %.4f，实际 %.4f", actualSpanRatio, result.ComparisonData.SpanRatio)
			}
		})
	}
}

func containsSubstring(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsSubstringHelper(s, substr))
}

func containsSubstringHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
