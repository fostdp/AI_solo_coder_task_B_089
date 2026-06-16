package form_comparator

import (
	"math"

	"plankroad-backend/models"
)

// GetPlankTypeConfig 根据栈道类型获取默认配置
func GetPlankTypeConfig(plankType string) PlankTypeConfig {
	if cfg, ok := PlankTypePresets[plankType]; ok {
		return cfg
	}
	return PlankTypePresets[models.PlankTypeStandard]
}

// BuildPlankTypeConfig 根据遗址信息和栈道类型构建配置
func BuildPlankTypeConfig(site *models.PlankroadSite, plankType string) PlankTypeConfig {
	cfg := GetPlankTypeConfig(plankType)

	if site.BeamInsertDepth > 0 {
		cfg.InsertDepth = site.BeamInsertDepth
	}
	if site.CliffAngle > 0 {
		cfg.CliffAngle = site.CliffAngle
	}
	if !site.HasPillar {
		cfg.HasPillar = false
		cfg.PillarCount = 0
		cfg.PillarHeight = 0
	}

	return cfg
}

// CalculatePlankCapacity 计算不同栈道形式的理论承载力
func CalculatePlankCapacity(cfg PlankTypeConfig, woodProp MaterialProps) CapacityResult {
	h := 0.30
	b := 0.25
	L := cfg.BeamLength

	I := b * math.Pow(h, 3) / 12.0
	W := I / (h / 2.0)
	maxMoment := woodProp.AllowStress * 1e6 * W
	maxShear := 0.667 * 0.6 * woodProp.AllowStress * 1e6 * b * h

	if L < 0.01 {
		L = 0.01
	}

	var allowLoad float64
	switch cfg.Type {
	case models.PlankTypeStandard:
		allowLoad = 8 * maxMoment / (L * L)
	case models.PlankTypeNoPillar:
		allowLoad = 2 * maxMoment / (L * L)
	case models.PlankTypeCliffHugging:
		angleRad := cfg.CliffAngle * math.Pi / 180.0
		sinAngle := math.Sin(angleRad)
		if sinAngle < 0 {
			sinAngle = 0
		}
		allowLoad = 8 * maxMoment / (L * L) * sinAngle
	default:
		allowLoad = 8 * maxMoment / (L * L)
	}

	return CapacityResult{
		MaxMoment: maxMoment,
		MaxShear:  maxShear,
		AllowLoad: allowLoad,
	}
}

// CalculateMaterialUsage 计算材料用量
func CalculateMaterialUsage(cfg PlankTypeConfig, beamCount int) MaterialUsageResult {
	beamVolume := cfg.BeamLength * 0.25 * 0.30
	beamWoodVolume := beamVolume * float64(beamCount)

	var pillarWoodVolume float64
	if cfg.HasPillar && cfg.PillarCount > 0 {
		pillarWoodVolume = 0.2 * 0.2 * cfg.PillarHeight * float64(cfg.PillarCount) * float64(beamCount)
	}

	return MaterialUsageResult{
		TotalWoodVolume:  beamWoodVolume + pillarWoodVolume,
		BeamWoodVolume:   beamWoodVolume,
		PillarWoodVolume: pillarWoodVolume,
	}
}

// GetPlankTypeProsCons 获取栈道形式的优缺点
func GetPlankTypeProsCons(plankType string) (pros, cons []string) {
	switch plankType {
	case models.PlankTypeStandard:
		pros = []string{
			"结构受力合理，简支梁弯矩小",
			"安全系数高，承载力大",
			"可实现较大跨度",
			"施工工艺成熟",
		}
		cons = []string{
			"需要立柱，受地形限制",
			"木材用量大",
			"立柱易受洪水冲击",
		}
	case models.PlankTypeNoPillar:
		pros = []string{
			"无需立柱，适应陡峭地形",
			"下方净空大，不受洪水影响",
			"结构简洁",
		}
		cons = []string{
			"悬挑受力，弯矩大",
			"跨度受限，梁插入岩壁要深",
			"安全储备较低",
			"对岩壁完整性要求高",
		}
	case models.PlankTypeCliffHugging:
		pros = []string{
			"贴崖修建，结构最稳固",
			"对岩壁破坏小",
			"抗风抗震性能好",
		}
		cons = []string{
			"栈道狭窄，通行困难",
			"依赖天然岩壁凹槽",
			"路线选择受限",
			"视线较差，惊险感最强",
		}
	default:
		pros = []string{"结构合理"}
		cons = []string{}
	}
	return pros, cons
}

// CompareAllForms 对比所有栈道形式
func CompareAllForms(site *models.PlankroadSite, woodProp MaterialProps, beamCount int) []ComparisonItem {
	types := []string{models.PlankTypeStandard, models.PlankTypeNoPillar, models.PlankTypeCliffHugging}
	items := make([]ComparisonItem, 0, len(types))

	var stdCapacity float64
	var stdMaterial float64

	for i, plankType := range types {
		cfg := BuildPlankTypeConfig(site, plankType)
		capacity := CalculatePlankCapacity(cfg, woodProp)
		material := CalculateMaterialUsage(cfg, beamCount)
		pros, cons := GetPlankTypeProsCons(plankType)

		if i == 0 {
			stdCapacity = capacity.AllowLoad
			stdMaterial = material.TotalWoodVolume
		}

		loadIdx := capacity.AllowLoad / stdCapacity * 100
		materialIdx := material.TotalWoodVolume / stdMaterial * 100
		safetyIdx := calculateSafetyIndex(cfg, capacity)
		overall := loadIdx*0.4 + (200-materialIdx)*0.3 + safetyIdx*0.3

		items = append(items, ComparisonItem{
			PlankType:       plankType,
			Description:     cfg.Description,
			LiteratureRef:   cfg.LiteratureRef,
			Capacity:        capacity,
			MaterialUsage:   material,
			Pros:            pros,
			Cons:            cons,
			LoadCapacityIdx: loadIdx,
			MaterialIdx:     materialIdx,
			SafetyIdx:       safetyIdx,
			OverallScore:    overall,
		})
	}

	return items
}

// calculateSafetyIndex 计算安全指数
func calculateSafetyIndex(cfg PlankTypeConfig, capacity CapacityResult) float64 {
	baseIdx := 70.0

	if cfg.HasPillar {
		baseIdx += 15
	}

	insertRatio := cfg.InsertDepth / cfg.BeamLength
	if insertRatio >= 0.5 {
		baseIdx += 10
	} else if insertRatio >= 0.3 {
		baseIdx += 5
	}

	if cfg.CliffAngle >= 85 {
		baseIdx -= 5
	} else if cfg.CliffAngle >= 60 {
		baseIdx += 5
	}

	return math.Min(100, math.Max(50, baseIdx))
}
