package simulation

import (
	"math"
	"plankroad-backend/models"
	"time"
)

// ============================================
// 碳纤维(CFRP)加固栈道效果仿真
// 新增独立文件，不修改原有代码
// ============================================

type CFRPMaterial struct {
	ElasticModulus  float64 // GPa
	TensileStrength float64 // MPa
	UltimateStrain  float64 // 极限拉应变
	Density         float64 // kg/m³
	CostPerSqm      float64 // 元/平方米
}

var StandardCFRP = CFRPMaterial{
	ElasticModulus:  230,    // 高强度碳纤维模量
	TensileStrength: 3500,   // 抗拉强度 MPa
	UltimateStrain:  0.015,  // 1.5% 极限应变
	Density:         1.8,    // g/cm³
	CostPerSqm:      1200,   // 约1200元/平米
}

type ReinforcementAnalysis struct {
	OriginalSection *SectionProperties
	ReinforcedSection *SectionProperties
	CFRPConfig      *models.CFRPConfig
	WoodProp        MaterialProps
}

type SectionProperties struct {
	Width          float64 // 截面宽度 m
	Height         float64 // 截面高度 m
	Area           float64 // 截面积 m²
	Inertia        float64 // 惯性矩 m⁴
	CentroidY      float64 // 形心Y坐标
	ReinforceArea  float64 // 加固面积 m²
	EffectiveDepth float64 // 有效高度
}

// 创建默认CFRP配置
func NewDefaultCFRPConfig() *models.CFRPConfig {
	return &models.CFRPConfig{
		LayerCount:      2,
		LayerThickness:  0.167, // 每平米200g碳纤维布厚度约0.167mm
		Width:           200,   // 200mm宽
		ElasticModulus:  StandardCFRP.ElasticModulus,
		TensileStrength: StandardCFRP.TensileStrength,
		BondStrength:    2.5,   // 粘结强度MPa
		ReinforceMode:   "bottom",
	}
}

// 计算加固前后的截面特性
func CalculateReinforcedSection(
	original *models.StructuralSimulation,
	cfg *models.CFRPConfig,
	woodProp MaterialProps,
) *ReinforcementAnalysis {

	// 原截面：木梁 0.25m宽 × 0.30m高
	originalSection := &SectionProperties{
		Width:     0.25,
		Height:    0.30,
		Area:      0.25 * 0.30,
		Inertia:   0.25 * math.Pow(0.30, 3) / 12,
		CentroidY: 0.15,
	}

	// 计算CFRP面积
	cfrpThickness := float64(cfg.LayerCount) * cfg.LayerThickness / 1000.0 // mm->m
	cfrpWidth := cfg.Width / 1000.0 // mm->m
	cfrpArea := cfrpThickness * cfrpWidth

	// 模量比：CFRP模量 / 木材模量
	modularRatio := (cfg.ElasticModulus * 1e9) / (woodProp.ElasticModulus * 1e6)

	// 换算截面：CFRP面积乘以模量比
	transformedArea := cfrpArea * modularRatio

	// 加固后截面形心（底部加固）
	totalArea := originalSection.Area + transformedArea
	centroidY := (originalSection.Area*originalSection.CentroidY + 
		transformedArea*0.0) / totalArea

	// 加固后惯性矩（平行移轴公式）
	newInertia := originalSection.Inertia + 
		originalSection.Area * math.Pow(originalSection.CentroidY-centroidY, 2) +
		transformedArea * math.Pow(centroidY, 2)

	reinforcedSection := &SectionProperties{
		Width:          originalSection.Width,
		Height:         originalSection.Height,
		Area:           totalArea,
		Inertia:        newInertia,
		CentroidY:      centroidY,
		ReinforceArea:  cfrpArea,
		EffectiveDepth: originalSection.Height - centroidY,
	}

	return &ReinforcementAnalysis{
		OriginalSection:   originalSection,
		ReinforcedSection: reinforcedSection,
		CFRPConfig:        cfg,
		WoodProp:          woodProp,
	}
}

// 模拟加固效果
func SimulateCFRPReinforcement(
	original *models.StructuralSimulation,
	cfg *models.CFRPConfig,
	site *models.PlankroadSite,
) *models.CFRPReinforcement {

	woodProp := getWoodProp(site.WoodType)
	analysis := CalculateReinforcedSection(original, cfg, woodProp)

	// 计算应力降低系数
	// 加固后惯性矩增加，应力按比例降低
	stressReduction := 1.0 - analysis.OriginalSection.Inertia/analysis.ReinforcedSection.Inertia
	if stressReduction < 0 {
		stressReduction = 0
	}

	// 计算加固后的仿真结果（创建副本，修改关键指标）
	reinforcedSim := *original
	reinforcedSim.SimID = 0 // 新仿真
	reinforcedSim.SimTime = time.Now()

	// 应力降低
	reinforcedSim.MaxWoodStress = original.MaxWoodStress * (1.0 - stressReduction*0.7)
	reinforcedSim.MinWoodStress = original.MinWoodStress * (1.0 - stressReduction*0.7)

	// 挠度降低（刚度与惯性矩成正比）
	deflectionReduction := 1.0 - analysis.OriginalSection.Inertia/analysis.ReinforcedSection.Inertia
	if deflectionReduction < 0 {
		deflectionReduction = 0
	}
	reinforcedSim.MaxDeflectionMM = original.MaxDeflectionMM * (1.0 - deflectionReduction*0.8)

	// 安全系数提升
	oldSF := original.SafetyFactor
	newSF := oldSF * (1.0 + stressReduction*0.5)
	if newSF > 5.0 {
		newSF = 5.0
	}
	reinforcedSim.SafetyFactor = newSF

	// 计算加固效果
	effectiveness := &models.CFRPEffectiveness{
		StressReductionPercent:    stressReduction * 100 * 0.7,  // 实际应力降低约为理论的70%
		DeflectionReductionPercent: deflectionReduction * 100 * 0.8,
		SFImprovement:             newSF - oldSF,
		CrackWidthReduction:       stressReduction * 100 * 0.5,  // 裂缝宽度降低约为应力降低的50%
	}

	// 寿命延长：安全系数提升越大，寿命越长
	lifeExtension := effectiveness.SFImprovement * 15 // 每提升0.1安全系数，延长1.5年
	if lifeExtension > 50 {
		lifeExtension = 50
	}
	effectiveness.LifespanExtensionYears = lifeExtension

	// 计算成本
	beamCount := len(cfg.BeamIDs)
	if beamCount == 0 {
		beamCount = site.BeamCount
	}
	beamLength := 2.5 // 每梁加固长度m
	areaPerBeam := beamLength * cfg.Width / 1000.0
	totalArea := areaPerBeam * float64(beamCount) * float64(cfg.LayerCount)

	materialCost := totalArea * StandardCFRP.CostPerSqm
	constructionCost := materialCost * 0.8 // 施工费约为材料费的80%

	effectiveness.MaterialCost = materialCost
	effectiveness.ConstructionCost = constructionCost

	// 成本效益比：每元投资获得的寿命延长
	if (materialCost + constructionCost) > 0 {
		effectiveness.CostBenefitRatio = lifeExtension / ((materialCost + constructionCost) / 10000)
	}

	// 推荐条件：应力降低>15% 或 安全系数提升>0.3 且 造价<50万
	effectiveness.Recommended = (effectiveness.StressReductionPercent > 15 || 
		effectiveness.SFImprovement > 0.3) && 
		(materialCost + constructionCost) < 500000

	return &models.CFRPReinforcement{
		SiteID:        site.SiteID,
		OriginalSim:   original,
		ReinforcedSim: &reinforcedSim,
		CFRPConfig:    cfg,
		Effectiveness: effectiveness,
		CreatedAt:     time.Now(),
	}
}

// 获取加固方式描述
func GetReinforceModeDescription(mode string) string {
	switch mode {
	case "bottom":
		return "底贴式：碳纤维布粘贴于梁底，受拉区加固"
	case "side":
		return "侧贴式：碳纤维布粘贴于梁两侧，抗剪加固"
	case "u_shaped":
		return "U型包裹：碳纤维布U型包裹，抗弯+抗剪综合加固"
	default:
		return "底贴式加固"
	}
}
