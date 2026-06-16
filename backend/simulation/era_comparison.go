package simulation

import (
	"plankroad-backend/config"
	"plankroad-backend/models"
	"plankroad-backend/pkg/era_comparator"
	"time"
)

// ============================================
// 跨时代桥梁对比：已重构为独立模块 pkg/era_comparator
// 本文件作为兼容层，转发调用到新模块
// ============================================

// ModernBridgeType 兼容别名
type ModernBridgeType = era_comparator.ModernBridgeType

// ModernBridgeTypes 兼容别名
var ModernBridgeTypes = era_comparator.ModernBridgeTypes

// AncientBridgeTech 兼容别名（匿名结构体映射）
var AncientBridgeTech = map[string]struct {
	MaxSpan          float64
	MaterialStrength float64
	Year             int
	Description      string
}{
	"plank_road": {
		MaxSpan:          3.0,
		MaterialStrength: 15,
		Year:             -300,
		Description:      "古栈道：战国-秦汉时期，木质悬臂/简支结构",
	},
	"stone_arch": {
		MaxSpan:          37,
		MaterialStrength: 40,
		Year:             605,
		Description:      "石拱桥：隋代李春设计，拱券结构",
	},
	"chain_bridge": {
		MaxSpan:          100,
		MaterialStrength: 200,
		Year:             1706,
		Description:      "铁索桥：清代，铁链悬索结构",
	},
}

// CompareEra 转发调用
func CompareEra(site *models.PlankroadSite, ancientSim *models.StructuralSimulation, modernBridgeType string) *models.EraComparison {
	return era_comparator.CompareEra(site, ancientSim, modernBridgeType)
}

// calculateModernBridge 转发调用（内部使用）
func calculateModernBridge(bridge ModernBridgeType, span float64, ancientSim *models.StructuralSimulation) *models.ModernBridgeModel {
	ecBridge := era_comparator.ModernBridgeType{
		Type:             bridge.Type,
		Name:             bridge.Name,
		MaxSpan:          bridge.MaxSpan,
		MainMaterial:     bridge.MainMaterial,
		MaterialStrength: bridge.MaterialStrength,
		ElasticModulus:   bridge.ElasticModulus,
		Density:          bridge.Density,
		TypicalYear:      bridge.TypicalYear,
	}
	return era_comparator.CalculateModernBridge(ecBridge, span, ancientSim)
}

// CompareAllPlankTypes 保持原功能（栈道形式对比，内部调用form_comparator）
func CompareAllPlankTypes(site *models.PlankroadSite, readings []models.SensorReading) *models.PlankTypeComparison {
	_ = getWoodProp(site.WoodType)

	plankTypes := []string{
		models.PlankTypeStandard,
		models.PlankTypeNoPillar,
		models.PlankTypeCliffHugging,
	}

	simulations := make(map[string]*models.StructuralSimulation)
	stressRatio := make(map[string]float64)
	deflectionRatio := make(map[string]float64)
	sfComparison := make(map[string]float64)
	materialUsage := make(map[string]float64)
	advantages := make(map[string][]string)
	disadvantages := make(map[string][]string)

	standardSim := runSimWithPlankType(site, readings, models.PlankTypeStandard)
	simulations[models.PlankTypeStandard] = standardSim
	stressRatio[models.PlankTypeStandard] = 1.0
	deflectionRatio[models.PlankTypeStandard] = 1.0
	sfComparison[models.PlankTypeStandard] = standardSim.SafetyFactor

	vol, _ := CalculateMaterialUsage(GetPlankTypeConfig(models.PlankTypeStandard), site.BeamCount)
	materialUsage[models.PlankTypeStandard] = vol
	pros, cons := GetPlankTypeProsCons(models.PlankTypeStandard)
	advantages[models.PlankTypeStandard] = pros
	disadvantages[models.PlankTypeStandard] = cons

	bestType := models.PlankTypeStandard
	bestSF := standardSim.SafetyFactor

	for _, pt := range plankTypes[1:] {
		sim := runSimWithPlankType(site, readings, pt)
		simulations[pt] = sim

		if standardSim.MaxWoodStress > 0 {
			stressRatio[pt] = sim.MaxWoodStress / standardSim.MaxWoodStress
		}
		if standardSim.MaxDeflectionMM > 0 {
			deflectionRatio[pt] = sim.MaxDeflectionMM / standardSim.MaxDeflectionMM
		}
		sfComparison[pt] = sim.SafetyFactor

		vol, _ := CalculateMaterialUsage(GetPlankTypeConfig(pt), site.BeamCount)
		materialUsage[pt] = vol

		pros, cons := GetPlankTypeProsCons(pt)
		advantages[pt] = pros
		disadvantages[pt] = cons

		if sim.SafetyFactor > bestSF {
			bestSF = sim.SafetyFactor
			bestType = pt
		}
	}

	if site.CliffAngle > 70 {
		if sfComparison[models.PlankTypeNoPillar] > sfComparison[bestType]*0.8 {
			bestType = models.PlankTypeNoPillar
		}
	}

	return &models.PlankTypeComparison{
		SiteID:       site.SiteID,
		BaseType:     models.PlankTypeStandard,
		CompareTypes: plankTypes,
		Simulations:  simulations,
		ComparisonResult: &models.PlankCompareResult{
			BestType:        bestType,
			StressRatio:     stressRatio,
			DeflectionRatio: deflectionRatio,
			SFComparison:    sfComparison,
			MaterialUsage:   materialUsage,
			Advantages:      advantages,
			Disadvantages:   disadvantages,
		},
		CreatedAt: time.Now(),
	}
}

// runSimWithPlankType 使用指定栈道类型运行仿真
func runSimWithPlankType(site *models.PlankroadSite, readings []models.SensorReading, plankType string) *models.StructuralSimulation {
	originalType := site.PlankType
	defer func() { site.PlankType = originalType }()

	site.PlankType = plankType
	cfg := BuildPlankTypeConfig(site, plankType)
	site.HasPillar = cfg.HasPillar
	site.CliffAngle = cfg.CliffAngle
	site.BeamInsertDepth = cfg.InsertDepth

	solver := NewSolver(&config.FEMConfig{ElementSize: 0.3})
	sim, _ := solver.Simulate(site, readings)
	return sim
}

// getSitePlankType 获取遗址栈道类型
func getSitePlankType(site *models.PlankroadSite) string {
	if site.PlankType != "" {
		return site.PlankType
	}
	return models.PlankTypeStandard
}

// calculateMaterialEfficiency 测试兼容
func calculateMaterialEfficiency(modern ModernBridgeType, ancient struct {
	MaxSpan          float64
	MaterialStrength float64
	Year             int
	Description      string
}) float64 {
	modernEfficiency := modern.MaterialStrength / modern.Density * 1000
	ancientEfficiency := ancient.MaterialStrength / 550 * 1000
	return modernEfficiency / ancientEfficiency
}

// calculateCostRatio 测试兼容
func calculateCostRatio(ancientSpan, modernSpan float64) float64 {
	ancientCostPerMeter := 1000 * 50
	modernCostPerMeter := 40000 * 25
	return float64(modernCostPerMeter) / float64(ancientCostPerMeter)
}

// generateLeapDescription 测试兼容
func generateLeapDescription(bridgeType string) string {
	switch bridgeType {
	case "suspension":
		return "从3米木梁到1991米钢索，跨度提升660倍。材料从木材(15MPa)到高强度钢(1860MPa)，强度提升124倍。古人凭人力凿岩插梁，今人靠精密力学和巨型机械跨越江海，这是2300年工程文明的伟大跨越。"
	case "cable_stayed":
		return "从悬臂木梁到千米级斜拉桥，是结构力学、材料科学和施工技术的综合跨越。斜拉索的空间力系设计，代表了现代桥梁工程的最高水平。"
	case "box_girder":
		return "从木材受弯到预应力混凝土，人类掌握了主动控制结构内力的技术。预应力的发明让混凝土也能跨越数百米，这是材料利用效率的革命。"
	default:
		return "2300年的工程技术跨越，从材料、力学、施工到美学的全面进步。"
	}
}
