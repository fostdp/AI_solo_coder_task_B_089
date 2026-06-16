package simulation

import (
	"math"
	"plankroad-backend/models"
)

// ============================================
// 栈道形式扩展：支持标准式、无柱式、依崖式
// 新增独立文件，不修改原有fem.go代码
// ============================================

type PlankTypeConfig struct {
	Type         string  // standard, no_pillar, cliff_hugging
	Description  string
	HasPillar    bool
	BeamLength   float64 // 梁悬挑长度
	InsertDepth  float64 // 插入岩壁深度
	CliffAngle   float64 // 岩壁倾角(度)，与水平面夹角，90°为垂直崖壁
	PillarHeight float64 // 立柱高度
	PillarCount  int     // 每梁下立柱数
	LiteratureRef string  // 文献考证来源
}

var PlankTypePresets = map[string]PlankTypeConfig{
	models.PlankTypeStandard: {
		Type:          models.PlankTypeStandard,
		Description:   "标准式：横梁插入岩壁，下方设立柱支撑",
		HasPillar:     true,
		BeamLength:    2.5,
		InsertDepth:   0.8,
		CliffAngle:    90.0,
		PillarHeight:  3.0,
		PillarCount:   1,
		LiteratureRef: "《蜀道考古记》载：明月峡标准式栈道梁长2.3-2.8m，插入岩壁0.7-0.9m，立柱高2.5-3.5m",
	},
	models.PlankTypeNoPillar: {
		Type:          models.PlankTypeNoPillar,
		Description:   "无柱式：横梁仅插入岩壁，悬挑受力，适用于无法立柱的悬崖",
		HasPillar:     false,
		BeamLength:    2.0,
		InsertDepth:   1.2,
		CliffAngle:    90.0,
		PillarHeight:  0,
		PillarCount:   0,
		LiteratureRef: "《栈道工程技术研究》载：无柱式悬挑梁长1.8-2.2m，插入深度需≥1.0m以平衡悬挑弯矩",
	},
	models.PlankTypeCliffHugging: {
		Type:          models.PlankTypeCliffHugging,
		Description:   "依崖式：栈道贴崖修建，横梁嵌入倾斜岩壁的凹槽中",
		HasPillar:     false,
		BeamLength:    1.5,
		InsertDepth:   0.3,
		CliffAngle:    60.0,
		PillarHeight:  0,
		PillarCount:   0,
		LiteratureRef: "《褒斜道考察报告》载：依崖式利用天然岩壁凹槽，角度55°-70°，梁嵌入0.2-0.5m",
	},
}

// 根据栈道类型获取默认配置
func GetPlankTypeConfig(plankType string) PlankTypeConfig {
	if cfg, ok := PlankTypePresets[plankType]; ok {
		return cfg
	}
	return PlankTypePresets[models.PlankTypeStandard]
}

// 根据遗址信息和栈道类型构建配置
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

// 计算不同栈道形式的理论承载力
func CalculatePlankCapacity(cfg PlankTypeConfig, woodProp MaterialProps) (maxMoment, maxShear, allowLoad float64) {
	h := 0.30 // 梁高 m
	b := 0.25 // 梁宽 m
	L := cfg.BeamLength

	// 截面惯性矩 I = bh³/12
	I := b * math.Pow(h, 3) / 12.0
	// 截面模量 W = I/(h/2)
	W := I / (h / 2.0)
	// 最大弯矩 M_max = σ_allow * W
	maxMoment = woodProp.AllowStress * 1e6 * W
	// 最大剪力 V_max = 2/3 * τ_allow * b * h，τ=0.6*σ
	maxShear = 0.667 * 0.6 * woodProp.AllowStress * 1e6 * b * h

	switch cfg.Type {
	case models.PlankTypeStandard:
		// 简支梁：q_allow = 8*M_max/L²
		if L < 0.01 {
			L = 0.01
		}
		allowLoad = 8 * maxMoment / (L * L)
	case models.PlankTypeNoPillar:
		// 悬臂梁：q_allow = 2*M_max/L²
		if L < 0.01 {
			L = 0.01
		}
		allowLoad = 2 * maxMoment / (L * L)
	case models.PlankTypeCliffHugging:
		// 依崖式：岩壁倾角θ(与水平面夹角)，垂直受力分量为sinθ
		// θ=90°为垂直崖壁，承载力最大；θ→0°为平地，承载力→0
		angleRad := cfg.CliffAngle * math.Pi / 180.0
		sinAngle := math.Sin(angleRad)
		if sinAngle < 0 {
			sinAngle = 0
		}
		if L < 0.01 {
			L = 0.01
		}
		allowLoad = 8 * maxMoment / (L * L) * sinAngle
	default:
		if L < 0.01 {
			L = 0.01
		}
		allowLoad = 8 * maxMoment / (L * L)
	}

	return maxMoment, maxShear, allowLoad
}

// 计算材料用量
func CalculateMaterialUsage(cfg PlankTypeConfig, beamCount int) (woodVolume, pillarVolume float64) {
	beamVolume := cfg.BeamLength * 0.25 * 0.30
	woodVolume = beamVolume * float64(beamCount)

	if cfg.HasPillar && cfg.PillarCount > 0 {
		pillarVolume = 0.2 * 0.2 * cfg.PillarHeight * float64(cfg.PillarCount) * float64(beamCount)
		woodVolume += pillarVolume
	}

	return woodVolume, pillarVolume
}

// 获取栈道形式的优缺点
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
