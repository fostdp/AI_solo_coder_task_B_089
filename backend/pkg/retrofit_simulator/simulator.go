package retrofit_simulator

import (
	"math"
	"plankroad-backend/models"
	"time"
)

var StandardCFRP = CFRPMaterial{
	ElasticModulus:  230,
	TensileStrength: 3500,
	UltimateStrain:  0.015,
	Density:         1.8,
	CostPerSqm:      1200,
}

var WoodMaterials = map[string]MaterialProps{
	"柏木":   {10000.0, 0.35, 580.0, 5.0e-6, 12.0, 0, 0.0},
	"青冈木":  {12000.0, 0.32, 780.0, 4.5e-6, 15.0, 0, 0.0},
	"松木":   {9000.0, 0.38, 500.0, 5.5e-6, 10.0, 0, 0.0},
	"栎木":   {11000.0, 0.33, 700.0, 4.8e-6, 14.0, 0, 0.0},
	"杉木":   {8500.0, 0.36, 450.0, 5.2e-6, 9.0, 0, 0.0},
}

func getWoodProp(name string) MaterialProps {
	if p, ok := WoodMaterials[name]; ok {
		return p
	}
	return MaterialProps{10000.0, 0.35, 600.0, 5.0e-6, 12.0, 0, 0}
}

func NewDefaultCFRPConfig() *models.CFRPConfig {
	return &models.CFRPConfig{
		LayerCount:      2,
		LayerThickness:  0.167,
		Width:           200,
		ElasticModulus:  StandardCFRP.ElasticModulus,
		TensileStrength: StandardCFRP.TensileStrength,
		BondStrength:    2.5,
		ReinforceMode:   "bottom",
	}
}

func CalculateInterfaceBond(cfg *models.CFRPConfig, woodProp MaterialProps) *InterfaceBondModel {
	bondStrength := cfg.BondStrength
	if bondStrength <= 0 {
		bondStrength = 2.5
	}

	cfrpThicknessMM := float64(cfg.LayerCount) * cfg.LayerThickness
	effectiveBondLen := math.Sqrt(cfg.ElasticModulus * 1000 * cfrpThicknessMM / math.Sqrt(bondStrength))

	bondSlipCoeff := 0.85
	if cfg.ReinforceMode == "side" {
		bondSlipCoeff = 0.75
	} else if cfg.ReinforceMode == "u_shaped" {
		bondSlipCoeff = 0.95
	}

	actualBondLen := 2000.0
	bondEfficiency := math.Min(1.0, actualBondLen/effectiveBondLen) * bondSlipCoeff
	if bondEfficiency < 0.3 {
		bondEfficiency = 0.3
	}
	if bondEfficiency > 1.0 {
		bondEfficiency = 1.0
	}

	peelRiskLevel := 1
	if bondEfficiency < 0.7 {
		peelRiskLevel++
	}
	if cfg.LayerCount > 3 {
		peelRiskLevel++
	}
	if cfg.ReinforceMode == "bottom" {
		peelRiskLevel++
	}
	if peelRiskLevel > 5 {
		peelRiskLevel = 5
	}

	return &InterfaceBondModel{
		BondStrength:     bondStrength,
		BondSlipCoeff:    bondSlipCoeff,
		EffectiveBondLen: effectiveBondLen,
		BondEfficiency:   bondEfficiency,
		PeelRiskLevel:    peelRiskLevel,
	}
}

func CalculateReinforcedSection(
	original *models.StructuralSimulation,
	cfg *models.CFRPConfig,
	woodProp MaterialProps,
) *ReinforcementAnalysis {

	interfaceModel := CalculateInterfaceBond(cfg, woodProp)

	originalSection := &SectionProperties{
		Width:     0.25,
		Height:    0.30,
		Area:      0.25 * 0.30,
		Inertia:   0.25 * math.Pow(0.30, 3) / 12,
		CentroidY: 0.15,
	}

	cfrpThickness := float64(cfg.LayerCount) * cfg.LayerThickness / 1000.0
	cfrpWidth := cfg.Width / 1000.0
	cfrpArea := cfrpThickness * cfrpWidth * interfaceModel.BondEfficiency

	modularRatio := (cfg.ElasticModulus * 1e9) / (woodProp.ElasticModulus * 1e6)

	transformedArea := cfrpArea * modularRatio

	totalArea := originalSection.Area + transformedArea
	if totalArea <= 0 {
		totalArea = originalSection.Area
	}
	centroidY := (originalSection.Area*originalSection.CentroidY +
		transformedArea*0.0) / totalArea

	newInertia := originalSection.Inertia +
		originalSection.Area*math.Pow(originalSection.CentroidY-centroidY, 2) +
		transformedArea*math.Pow(centroidY, 2)
	if newInertia <= originalSection.Inertia {
		newInertia = originalSection.Inertia * 1.001
	}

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
		InterfaceModel:    interfaceModel,
	}
}

func SimulateCFRPReinforcement(
	original *models.StructuralSimulation,
	cfg *models.CFRPConfig,
	site *models.PlankroadSite,
) *models.CFRPReinforcement {

	woodProp := getWoodProp(site.WoodType)
	analysis := CalculateReinforcedSection(original, cfg, woodProp)

	stressReduction := 1.0 - analysis.OriginalSection.Inertia/analysis.ReinforcedSection.Inertia
	if stressReduction < 0 {
		stressReduction = 0
	}

	reinforcedSim := *original
	reinforcedSim.SimID = 0
	reinforcedSim.SimTime = time.Now()

	reinforcedSim.MaxWoodStress = original.MaxWoodStress * (1.0 - stressReduction*0.7)
	reinforcedSim.MinWoodStress = original.MinWoodStress * (1.0 - stressReduction*0.7)

	deflectionReduction := 1.0 - analysis.OriginalSection.Inertia/analysis.ReinforcedSection.Inertia
	if deflectionReduction < 0 {
		deflectionReduction = 0
	}
	reinforcedSim.MaxDeflectionMM = original.MaxDeflectionMM * (1.0 - deflectionReduction*0.8)

	oldSF := original.SafetyFactor
	newSF := oldSF * (1.0 + stressReduction*0.5)
	if newSF > 5.0 {
		newSF = 5.0
	}
	reinforcedSim.SafetyFactor = newSF

	peelRiskDesc := "低"
	switch analysis.InterfaceModel.PeelRiskLevel {
	case 1:
		peelRiskDesc = "低"
	case 2:
		peelRiskDesc = "较低"
	case 3:
		peelRiskDesc = "中等"
	case 4:
		peelRiskDesc = "较高"
	case 5:
		peelRiskDesc = "高"
	}

	effectiveness := &models.CFRPEffectiveness{
		StressReductionPercent:     stressReduction * 100 * 0.7,
		DeflectionReductionPercent: deflectionReduction * 100 * 0.8,
		SFImprovement:              newSF - oldSF,
		CrackWidthReduction:        stressReduction * 100 * 0.5,
		InterfaceBond: &models.CFRPInterfaceBond{
			BondStrengthMPa:    analysis.InterfaceModel.BondStrength,
			BondSlipCoeff:      analysis.InterfaceModel.BondSlipCoeff,
			EffectiveBondLenMM: analysis.InterfaceModel.EffectiveBondLen,
			BondEfficiency:     analysis.InterfaceModel.BondEfficiency,
			PeelRiskLevel:      analysis.InterfaceModel.PeelRiskLevel,
			PeelRiskDesc:       peelRiskDesc,
		},
	}

	lifeExtension := effectiveness.SFImprovement * 15
	if lifeExtension > 50 {
		lifeExtension = 50
	}
	effectiveness.LifespanExtensionYears = lifeExtension

	beamCount := len(cfg.BeamIDs)
	if beamCount == 0 {
		beamCount = site.BeamCount
	}
	beamLength := 2.5
	areaPerBeam := beamLength * cfg.Width / 1000.0
	totalArea := areaPerBeam * float64(beamCount) * float64(cfg.LayerCount)

	materialCost := totalArea * StandardCFRP.CostPerSqm
	constructionCost := materialCost * 0.8

	effectiveness.MaterialCost = materialCost
	effectiveness.ConstructionCost = constructionCost

	if (materialCost + constructionCost) > 0 {
		effectiveness.CostBenefitRatio = lifeExtension / ((materialCost + constructionCost) / 10000)
	}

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
