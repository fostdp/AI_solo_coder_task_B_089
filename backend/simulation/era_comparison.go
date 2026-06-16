package simulation

import (
	"math"
	"plankroad-backend/config"
	"plankroad-backend/models"
	"time"
)

// ============================================
// 跨时代桥梁对比：古代栈道 vs 现代悬索桥
// 新增独立文件，不修改原有代码
// ============================================

type ModernBridgeType struct {
	Type            string  // suspension, cable_stayed, box_girder
	Name            string
	MaxSpan         float64 // 最大跨度 m
	MainMaterial    string
	MaterialStrength float64 // MPa
	ElasticModulus  float64 // GPa
	Density         float64 // kg/m³
	TypicalYear     int     // 典型建造年代
}

var ModernBridgeTypes = map[string]ModernBridgeType{
	"suspension": {
		Type:            "suspension",
		Name:            "现代悬索桥",
		MaxSpan:         1991,   // 明石海峡大桥 1991m
		MainMaterial:    "高强度钢",
		MaterialStrength: 1860,   // 钢绞线强度 MPa
		ElasticModulus:  200,    // GPa
		Density:         7850,   // kg/m³
		TypicalYear:     1998,
	},
	"cable_stayed": {
		Type:            "cable_stayed",
		Name:            "斜拉桥",
		MaxSpan:         1104,   // 俄罗斯岛大桥 1104m
		MainMaterial:    "钢箱梁+钢索",
		MaterialStrength: 1770,
		ElasticModulus:  200,
		Density:         7850,
		TypicalYear:     2012,
	},
	"box_girder": {
		Type:            "box_girder",
		Name:            "预应力混凝土箱梁桥",
		MaxSpan:         300,
		MainMaterial:    "C50混凝土+预应力钢束",
		MaterialStrength: 50,     // 混凝土强度 MPa
		ElasticModulus:  34.5,   // GPa
		Density:         2500,
		TypicalYear:     2000,
	},
}

// 古代桥梁技术参数
var AncientBridgeTech = map[string]struct {
	MaxSpan        float64
	MaterialStrength float64
	Year           int
	Description    string
}{
	"plank_road": {
		MaxSpan:        3.0,    // 最大跨度约3m
		MaterialStrength: 15,   // 木材抗弯强度 MPa
		Year:           -300,  // 公元前300年（秦代）
		Description:    "古栈道：战国-秦汉时期，木质悬臂/简支结构",
	},
	"stone_arch": {
		MaxSpan:        37,     // 赵州桥 37m
		MaterialStrength: 40,   // 石材抗压强度
		Year:           605,    // 隋代
		Description:    "石拱桥：隋代李春设计，拱券结构",
	},
	"chain_bridge": {
		MaxSpan:        100,    // 泸定桥 100m
		MaterialStrength: 200,  // 铁链条强度
		Year:           1706,   // 清代
		Description:    "铁索桥：清代，铁链悬索结构",
	},
}

// 进行跨时代对比
func CompareEra(site *models.PlankroadSite, ancientSim *models.StructuralSimulation, modernBridgeType string) *models.EraComparison {

	ancientTech := AncientBridgeTech["plank_road"]
	modernBridge := ModernBridgeTypes[modernBridgeType]
	if modernBridge.Type == "" {
		modernBridge = ModernBridgeTypes["suspension"]
	}

	// 共同比较跨度：取古栈道梁长和现代桥典型跨度
	ancientSpan := site.TotalLength / float64(site.BeamCount) * 3.0
	modernSpan := math.Min(modernBridge.MaxSpan, 500) // 用500m做对比

	// 古代栈道模型
	ancientBridge := &models.AncientBridgeModel{
		Type:           "plank_road",
		PlankType:      getSitePlankType(site),
		MaterialWood:   site.WoodType,
		MaterialRock:   site.RockType,
		MaxSpan:        ancientSpan,
		MaxWoodStress:  ancientSim.MaxWoodStress,
		MaxRockStress:  ancientSim.MaxRockStress,
		SafetyFactor:   ancientSim.SafetyFactor,
		DeflectionMM:   ancientSim.MaxDeflectionMM,
		ConstructionYear: ancientTech.Year,
	}

	// 现代桥梁模型（简化力学计算）
	modern := calculateModernBridge(modernBridge, modernSpan, ancientSim)

	// 对比数据
	compareData := &models.EraCompareData{
		SpanRatio:          modernSpan / ancientSpan,
		StrengthRatio:      modernBridge.MaterialStrength / ancientTech.MaterialStrength,
		MaterialEfficiency: calculateMaterialEfficiency(modernBridge, ancientTech),
		SafetyMarginRatio:  modern.SafetyFactor / ancientSim.SafetyFactor,
		ConstructionDifficulty: 10, // 古代靠人力，难度极高
		ModernDifficulty:   3,    // 现代有大型机械
		DurabilityYears: map[string]float64{
			"ancient": 2000,  // 古栈道已使用2000+年
			"modern":  100,   // 现代桥设计寿命100年
		},
		CostRatio:         calculateCostRatio(ancientSpan, modernSpan),
		TechnologicalLeap: generateLeapDescription(modernBridgeType),
	}

	return &models.EraComparison{
		AncientBridge: ancientBridge,
		ModernBridge:  modern,
		Span:          modernSpan,
		ComparisonData: compareData,
		CreatedAt:     time.Now(),
	}
}

// 计算现代桥梁简化力学模型
// 参考规范：JTG D60-2015《公路桥涵设计通用规范》
//         JTG/T 3365-01-2020《公路悬索桥设计规范》
func calculateModernBridge(bridge ModernBridgeType, span float64, ancientSim *models.StructuralSimulation) *models.ModernBridgeModel {
	if span <= 0 {
		span = 100
	}

	// 悬索桥简化计算：主缆成抛物线
	// 垂跨比 1:10（大跨度悬索桥典型值）
	sagSpanRatio := 0.1
	if bridge.Type == "cable_stayed" {
		sagSpanRatio = 0.05 // 斜拉桥垂跨比较小
	}
	sag := span * sagSpanRatio

	// 均布荷载：桥面自重+活载
	// 参考公路-I级车道荷载：均布荷载10.5kN/m²
	deckWidth := 25.0      // 桥面宽度（双向六车道+应急车道）
	deckHeight := 3.0      // 钢箱梁高度（大跨度桥典型梁高约为跨度的1/50-1/200）
	if span < 500 {
		deckHeight = 2.0
	}
	// 钢箱梁自重：按15-20kN/m估算（而非25*0.3*7850*9.81）
	deckLoad := 18.0 // kN/m，钢箱梁自重典型值
	liveLoad := 10.5 * deckWidth // kN/m，公路-I级车道荷载
	totalLoad := deckLoad + liveLoad

	// 主缆最大拉力 T = q*L²/(8*sag)
	cableTension := totalLoad * span * span / (8 * sag) // kN

	// 主缆应力计算
	// 主缆面积按强度反算：A = T / (σ_allow)，σ_allow = 0.4*f_u（部分预应力）
	cableAllowStress := 0.4 * bridge.MaterialStrength // MPa，按容许应力法
	if bridge.Type == "box_girder" {
		cableAllowStress = 0.5 * bridge.MaterialStrength
	}
	cableArea := cableTension / cableAllowStress / 1000 // m²（T为kN，除以1000转换为Pa再转MPa）
	if cableArea < 0.001 {
		cableArea = 0.001
	}
	cableStress := cableTension / cableArea / 1000 // MPa

	// 加劲梁应力（简化计算，参考材料力学弯曲正应力公式 σ = M/W）
	// 悬索桥加劲梁弯矩约为简支梁的1/10-1/30
	deckBendingMoment := totalLoad * span * span / 120 // 简化：悬索桥加劲梁弯矩约为qL²/120
	if bridge.Type == "cable_stayed" {
		deckBendingMoment = totalLoad * span * span / 80
	} else if bridge.Type == "box_girder" {
		deckBendingMoment = totalLoad * span * span / 16 // 连续梁约qL²/16
	}
	// 钢箱梁截面模量：W ≈ 0.8 * B * H² / 6（箱形截面约为矩形的80%）
	deckSectionModulus := 0.8 * deckWidth * deckHeight * deckHeight / 6 // m³
	if deckSectionModulus < 0.001 {
		deckSectionModulus = 0.001
	}
	deckStress := deckBendingMoment / deckSectionModulus // kN/m² → MPa（1MPa=1N/mm²=1000kN/m²）
	deckStress = deckStress / 1000.0                     // 转换为MPa

	// 挠度控制：按规范 L/500 ~ L/1000
	deflectionLimitRatio := 1000.0
	if bridge.Type == "box_girder" {
		deflectionLimitRatio = 600.0 // 混凝土桥刚度大，L/600
	}
	deflectionMM := span / deflectionLimitRatio * 1000 // mm

	// 安全系数：材料强度 / 最大工作应力
	maxWorkStress := math.Max(cableStress, deckStress)
	if maxWorkStress <= 0 {
		maxWorkStress = 1
	}
	safetyFactor := bridge.MaterialStrength / maxWorkStress
	// 现代桥梁安全系数规范要求：钢结构1.6-2.5，混凝土结构1.3-2.0
	if safetyFactor > 5 {
		safetyFactor = 5
	}
	if safetyFactor < 1.2 {
		safetyFactor = 1.2 // 保证最低安全储备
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

// 计算材料效率：单位重量的承载力
func calculateMaterialEfficiency(modern ModernBridgeType, ancient struct {
	MaxSpan        float64
	MaterialStrength float64
	Year           int
	Description    string
}) float64 {
	// 材料效率 = 强度 / 密度
	modernEfficiency := modern.MaterialStrength / modern.Density * 1000
	ancientEfficiency := ancient.MaterialStrength / 550 * 1000 // 木材密度约550kg/m³
	return modernEfficiency / ancientEfficiency
}

// 成本比估算
func calculateCostRatio(ancientSpan, modernSpan float64) float64 {
	// 古代成本：人力为主，假设每米1000人·天
	ancientCostPerMeter := 1000 * 50 // 每人天50元
	// 现代成本：悬索桥约3-5万/平米
	modernCostPerMeter := 40000 * 25 // 25m宽桥面

	return float64(modernCostPerMeter) / float64(ancientCostPerMeter)
}

// 生成技术跨越描述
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

// 获取遗址栈道类型
func getSitePlankType(site *models.PlankroadSite) string {
	if site.PlankType != "" {
		return site.PlankType
	}
	return models.PlankTypeStandard
}

// 获取所有栈道形式的理论承载力对比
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

	// 标准式作为基准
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

	// 计算其他形式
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

	// 考虑地形因素，如果是悬崖，无柱式可能更优
	if site.CliffAngle > 70 {
		if sfComparison[models.PlankTypeNoPillar] > sfComparison[bestType] * 0.8 {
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

// 使用指定栈道类型运行仿真（临时修改遗址类型，用完恢复）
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
