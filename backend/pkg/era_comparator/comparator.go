package era_comparator

import (
	"math"
	"time"

	"plankroad-backend/models"
)

// ModernBridgeTypes 现代桥梁类型库
var ModernBridgeTypes = map[string]ModernBridgeType{
	"suspension": {
		Type:             "suspension",
		Name:             "现代悬索桥",
		MaxSpan:          1991,
		MainMaterial:     "高强度钢",
		MaterialStrength: 1860,
		ElasticModulus:   200,
		Density:          7850,
		TypicalYear:      1998,
	},
	"cable_stayed": {
		Type:             "cable_stayed",
		Name:             "斜拉桥",
		MaxSpan:          1104,
		MainMaterial:     "钢箱梁+钢索",
		MaterialStrength: 1770,
		ElasticModulus:   200,
		Density:          7850,
		TypicalYear:      2012,
	},
	"box_girder": {
		Type:             "box_girder",
		Name:             "预应力混凝土箱梁桥",
		MaxSpan:          300,
		MainMaterial:     "C50混凝土+预应力钢束",
		MaterialStrength: 50,
		ElasticModulus:   34.5,
		Density:          2500,
		TypicalYear:      2000,
	},
}

// AncientBridgeTechs 古代桥梁技术参数库
var AncientBridgeTechs = map[string]AncientBridgeTech{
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

// BridgeSpecs 桥梁规范库
var BridgeSpecs = map[string]BridgeSpec{
	"suspension": {
		Code:                "JTG/T 3365-01-2020",
		CodeFullName:        "《公路悬索桥设计规范》",
		SagSpanRatio:        0.1,
		DeckLoad:            18.0,
		LiveLoad:            10.5,
		DeckWidth:           25.0,
		DeflectionLimitRatio: 1000.0,
		SFMin:               1.6,
		SFMax:               2.5,
	},
	"cable_stayed": {
		Code:                "JTG/T 3365-02-2020",
		CodeFullName:        "《公路斜拉桥设计规范》",
		SagSpanRatio:        0.05,
		DeckLoad:            18.0,
		LiveLoad:            10.5,
		DeckWidth:           25.0,
		DeflectionLimitRatio: 800.0,
		SFMin:               1.8,
		SFMax:               2.8,
	},
	"box_girder": {
		Code:                "JTG D60-2015",
		CodeFullName:        "《公路桥涵设计通用规范》",
		SagSpanRatio:        0,
		DeckLoad:            15.0,
		LiveLoad:            10.5,
		DeckWidth:           25.0,
		DeflectionLimitRatio: 600.0,
		SFMin:               1.3,
		SFMax:               2.0,
	},
}

// CompareEra 进行跨时代对比
func CompareEra(site *models.PlankroadSite, ancientSim *models.StructuralSimulation, modernBridgeType string) *models.EraComparison {
	ancientTech := AncientBridgeTechs["plank_road"]
	modernBridge := ModernBridgeTypes[modernBridgeType]
	if modernBridge.Type == "" {
		modernBridge = ModernBridgeTypes["suspension"]
	}

	ancientSpan := site.TotalLength / float64(site.BeamCount) * 3.0
	modernSpan := math.Min(modernBridge.MaxSpan, 500)

	ancientBridge := &models.AncientBridgeModel{
		Type:             "plank_road",
		PlankType:        getSitePlankType(site),
		MaterialWood:     site.WoodType,
		MaterialRock:     site.RockType,
		MaxSpan:          ancientSpan,
		MaxWoodStress:    ancientSim.MaxWoodStress,
		MaxRockStress:    ancientSim.MaxRockStress,
		SafetyFactor:     ancientSim.SafetyFactor,
		DeflectionMM:     ancientSim.MaxDeflectionMM,
		ConstructionYear: ancientTech.Year,
	}

	modern := CalculateModernBridge(modernBridge, modernSpan, ancientSim)

	compareData := &models.EraCompareData{
		SpanRatio:          modernSpan / ancientSpan,
		StrengthRatio:      modernBridge.MaterialStrength / ancientTech.MaterialStrength,
		MaterialEfficiency: calculateMaterialEfficiency(modernBridge, ancientTech),
		SafetyMarginRatio:  modern.SafetyFactor / ancientSim.SafetyFactor,
		ConstructionDifficulty: 10,
		ModernDifficulty:   3,
		DurabilityYears: map[string]float64{
			"ancient": 2000,
			"modern":  100,
		},
		CostRatio:         calculateCostRatio(ancientSpan, modernSpan),
		TechnologicalLeap: generateLeapDescription(modernBridgeType),
	}

	return &models.EraComparison{
		AncientBridge:  ancientBridge,
		ModernBridge:   modern,
		Span:           modernSpan,
		ComparisonData: compareData,
		CreatedAt:      time.Now(),
	}
}

// CalculateModernBridge 计算现代桥梁简化力学模型（导出函数供外部调用）
func CalculateModernBridge(bridge ModernBridgeType, span float64, ancientSim *models.StructuralSimulation) *models.ModernBridgeModel {
	spec := BridgeSpecs[bridge.Type]
	if spec.Code == "" {
		spec = BridgeSpecs["suspension"]
	}

	if span <= 0 {
		span = 100
	}

	sagSpanRatio := spec.SagSpanRatio
	sag := span * sagSpanRatio

	deckWidth := spec.DeckWidth
	deckHeight := 3.0
	if span < 500 {
		deckHeight = 2.0
	}
	if bridge.Type == "box_girder" {
		deckHeight = span / 50
	}

	deckLoad := spec.DeckLoad
	liveLoad := spec.LiveLoad * deckWidth
	totalLoad := deckLoad + liveLoad

	var cableTension, cableArea, cableStress float64
	if bridge.Type != "box_girder" {
		cableTension = totalLoad * span * span / (8 * sag)
		cableAllowStress := 0.4 * bridge.MaterialStrength
		if bridge.Type == "box_girder" {
			cableAllowStress = 0.5 * bridge.MaterialStrength
		}
		cableArea = cableTension / cableAllowStress / 1000
		if cableArea < 0.001 {
			cableArea = 0.001
		}
		cableStress = cableTension / cableArea / 1000
	} else {
		cableTension = 0
		cableArea = 0
		cableStress = 0
	}

	deckBendingMoment := totalLoad * span * span / 120
	if bridge.Type == "cable_stayed" {
		deckBendingMoment = totalLoad * span * span / 80
	} else if bridge.Type == "box_girder" {
		deckBendingMoment = totalLoad * span * span / 16
	}

	deckSectionModulus := 0.8 * deckWidth * deckHeight * deckHeight / 6
	if deckSectionModulus < 0.001 {
		deckSectionModulus = 0.001
	}
	deckStress := deckBendingMoment / deckSectionModulus / 1000.0

	deflectionLimitRatio := spec.DeflectionLimitRatio
	deflectionMM := span / deflectionLimitRatio * 1000

	var maxWorkStress float64
	if bridge.Type == "box_girder" {
		maxWorkStress = deckStress
	} else {
		maxWorkStress = math.Max(cableStress, deckStress)
	}
	if maxWorkStress <= 0 {
		maxWorkStress = 1
	}

	safetyFactor := bridge.MaterialStrength / maxWorkStress
	if safetyFactor > spec.SFMax {
		safetyFactor = spec.SFMax
	}
	if safetyFactor < spec.SFMin {
		safetyFactor = spec.SFMin
	}

	return &models.ModernBridgeModel{
		Type:             bridge.Type,
		MainMaterial:     bridge.MainMaterial,
		MaxSpan:          span,
		CableStrength:    cableStress,
		DeckStrength:     deckStress,
		MaxStress:        maxWorkStress,
		SafetyFactor:     safetyFactor,
		DeflectionMM:     deflectionMM,
		ConstructionYear: bridge.TypicalYear,
	}
}

// CompareAllBridges 对比所有现代桥梁类型
func CompareAllBridges(site *models.PlankroadSite, ancientSim *models.StructuralSimulation) map[string]*models.ModernBridgeModel {
	results := make(map[string]*models.ModernBridgeModel)
	for bridgeType := range ModernBridgeTypes {
		bridge := ModernBridgeTypes[bridgeType]
		span := math.Min(bridge.MaxSpan, 500)
		results[bridgeType] = CalculateModernBridge(bridge, span, ancientSim)
	}
	return results
}

// calculateMaterialEfficiency 计算材料效率：单位重量的承载力
func calculateMaterialEfficiency(modern ModernBridgeType, ancient AncientBridgeTech) float64 {
	modernEfficiency := modern.MaterialStrength / modern.Density * 1000
	ancientEfficiency := ancient.MaterialStrength / 550 * 1000
	return modernEfficiency / ancientEfficiency
}

// calculateCostRatio 成本比估算
func calculateCostRatio(ancientSpan, modernSpan float64) float64 {
	ancientCostPerMeter := 1000 * 50
	modernCostPerMeter := 40000 * 25
	return float64(modernCostPerMeter) / float64(ancientCostPerMeter)
}

// GenerateLeapDescription 生成技术跨越描述（导出函数）
func GenerateLeapDescription(bridgeType string) string {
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

// generateLeapDescription 生成技术跨越描述（内部调用）
func generateLeapDescription(bridgeType string) string {
	return GenerateLeapDescription(bridgeType)
}

// GetBridgeSpec 获取桥梁规范
func GetBridgeSpec(bridgeType string) BridgeSpec {
	spec, ok := BridgeSpecs[bridgeType]
	if !ok {
		return BridgeSpecs["suspension"]
	}
	return spec
}

// CalculateSafetyMargin 计算安全储备
func CalculateSafetyMargin(materialStrength, maxStress float64, spec BridgeSpec) float64 {
	if maxStress <= 0 {
		maxStress = 1
	}
	safetyFactor := materialStrength / maxStress
	if safetyFactor > spec.SFMax {
		safetyFactor = spec.SFMax
	}
	if safetyFactor < spec.SFMin {
		safetyFactor = spec.SFMin
	}
	return safetyFactor
}

// getSitePlankType 获取遗址栈道类型
func getSitePlankType(site *models.PlankroadSite) string {
	if site.PlankType != "" {
		return site.PlankType
	}
	return models.PlankTypeStandard
}

// GetMaterialEfficiencyTrend 获取材料效率发展趋势
func GetMaterialEfficiencyTrend() []struct {
	Era        string
	Year       int
	Efficiency float64
} {
	return []struct {
		Era        string
		Year       int
		Efficiency float64
	}{
		{"古栈道", -300, 15.0 / 550 * 1000},
		{"石拱桥", 605, 40.0 / 2500 * 1000},
		{"铁索桥", 1706, 200.0 / 7850 * 1000},
		{"钢箱梁桥", 1960, 345.0 / 7850 * 1000},
		{"预应力混凝土桥", 2000, 50.0 / 2500 * 1000},
		{"现代悬索桥", 2020, 1860.0 / 7850 * 1000},
	}
}
