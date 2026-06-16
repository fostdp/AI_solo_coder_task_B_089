package simulation

import (
	"plankroad-backend/models"
	"plankroad-backend/pkg/form_comparator"
)

// ============================================
// 栈道形式扩展：已重构为独立模块 pkg/form_comparator
// 本文件作为兼容层，转发调用到新模块
// ============================================

// PlankTypeConfig 兼容别名（指向 form_comparator.PlankTypeConfig）
type PlankTypeConfig = form_comparator.PlankTypeConfig

// PlankTypePresets 兼容别名
var PlankTypePresets = form_comparator.PlankTypePresets

// GetPlankTypeConfig 转发调用
func GetPlankTypeConfig(plankType string) PlankTypeConfig {
	return form_comparator.GetPlankTypeConfig(plankType)
}

// BuildPlankTypeConfig 转发调用
func BuildPlankTypeConfig(site *models.PlankroadSite, plankType string) PlankTypeConfig {
	return form_comparator.BuildPlankTypeConfig(site, plankType)
}

// CalculatePlankCapacity 转发调用（保持原有签名兼容）
func CalculatePlankCapacity(cfg PlankTypeConfig, woodProp MaterialProps) (maxMoment, maxShear, allowLoad float64) {
	fcProp := form_comparator.MaterialProps{
		ElasticModulus:   woodProp.ElasticModulus,
		PoissonRatio:     woodProp.PoissonRatio,
		Density:          woodProp.Density,
		Alpha:            woodProp.Alpha,
		AllowStress:      woodProp.AllowStress,
		ContactStiffness: woodProp.ContactStiffness,
		FrictionCoeff:    woodProp.FrictionCoeff,
	}
	result := form_comparator.CalculatePlankCapacity(cfg, fcProp)
	return result.MaxMoment, result.MaxShear, result.AllowLoad
}

// CalculateMaterialUsage 转发调用（保持原有签名兼容）
func CalculateMaterialUsage(cfg PlankTypeConfig, beamCount int) (woodVolume, pillarVolume float64) {
	result := form_comparator.CalculateMaterialUsage(cfg, beamCount)
	return result.TotalWoodVolume, result.PillarWoodVolume
}

// GetPlankTypeProsCons 转发调用
func GetPlankTypeProsCons(plankType string) (pros, cons []string) {
	return form_comparator.GetPlankTypeProsCons(plankType)
}
