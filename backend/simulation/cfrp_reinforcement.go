package simulation

import (
	"plankroad-backend/models"
	"plankroad-backend/pkg/retrofit_simulator"
)

// ============================================
// CFRP加固仿真：已重构为独立模块 pkg/retrofit_simulator
// 本文件作为兼容层，转发调用到新模块
// ============================================

// CFRPMaterial 兼容别名
type CFRPMaterial = retrofit_simulator.CFRPMaterial

// StandardCFRP 兼容别名
var StandardCFRP = retrofit_simulator.StandardCFRP

// InterfaceBondModel 兼容别名
type InterfaceBondModel = retrofit_simulator.InterfaceBondModel

// SectionProperties 兼容别名
type SectionProperties = retrofit_simulator.SectionProperties

// ReinforcementAnalysis 兼容别名
type ReinforcementAnalysis = retrofit_simulator.ReinforcementAnalysis

// NewDefaultCFRPConfig 转发调用
func NewDefaultCFRPConfig() *models.CFRPConfig {
	return retrofit_simulator.NewDefaultCFRPConfig()
}

// calculateInterfaceBond 转发调用（内部使用）
func calculateInterfaceBond(cfg *models.CFRPConfig, woodProp MaterialProps) *InterfaceBondModel {
	rsProp := retrofit_simulator.MaterialProps{
		ElasticModulus:   woodProp.ElasticModulus,
		PoissonRatio:     woodProp.PoissonRatio,
		Density:          woodProp.Density,
		Alpha:            woodProp.Alpha,
		AllowStress:      woodProp.AllowStress,
		ContactStiffness: woodProp.ContactStiffness,
		FrictionCoeff:    woodProp.FrictionCoeff,
	}
	return retrofit_simulator.CalculateInterfaceBond(cfg, rsProp)
}

// CalculateReinforcedSection 转发调用
func CalculateReinforcedSection(
	original *models.StructuralSimulation,
	cfg *models.CFRPConfig,
	woodProp MaterialProps,
) *ReinforcementAnalysis {
	rsProp := retrofit_simulator.MaterialProps{
		ElasticModulus:   woodProp.ElasticModulus,
		PoissonRatio:     woodProp.PoissonRatio,
		Density:          woodProp.Density,
		Alpha:            woodProp.Alpha,
		AllowStress:      woodProp.AllowStress,
		ContactStiffness: woodProp.ContactStiffness,
		FrictionCoeff:    woodProp.FrictionCoeff,
	}
	return retrofit_simulator.CalculateReinforcedSection(original, cfg, rsProp)
}

// SimulateCFRPReinforcement 转发调用
func SimulateCFRPReinforcement(
	original *models.StructuralSimulation,
	cfg *models.CFRPConfig,
	site *models.PlankroadSite,
) *models.CFRPReinforcement {
	return retrofit_simulator.SimulateCFRPReinforcement(original, cfg, site)
}

// GetReinforceModeDescription 转发调用
func GetReinforceModeDescription(mode string) string {
	return retrofit_simulator.GetReinforceModeDescription(mode)
}
