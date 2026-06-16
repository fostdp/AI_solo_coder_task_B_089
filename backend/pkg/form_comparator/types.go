package form_comparator

import "plankroad-backend/models"

// PlankTypeConfig 栈道形式配置
type PlankTypeConfig struct {
	Type          string  // standard, no_pillar, cliff_hugging
	Description   string
	HasPillar     bool
	BeamLength    float64 // 梁悬挑长度
	InsertDepth   float64 // 插入岩壁深度
	CliffAngle    float64 // 岩壁倾角(度)，与水平面夹角，90°为垂直崖壁
	PillarHeight  float64 // 立柱高度
	PillarCount   int     // 每梁下立柱数
	LiteratureRef string  // 文献考证来源
}

// PlankTypePresets 栈道形式预设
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

// MaterialProps 材料属性（从simulation包导入）
type MaterialProps struct {
	ElasticModulus   float64
	PoissonRatio     float64
	Density          float64
	Alpha            float64
	AllowStress      float64
	ContactStiffness float64
	FrictionCoeff    float64
}

// CapacityResult 承载力计算结果
type CapacityResult struct {
	MaxMoment float64 // 最大弯矩 N·m
	MaxShear  float64 // 最大剪力 N
	AllowLoad float64 // 容许均布荷载 N/m
}

// MaterialUsageResult 材料用量结果
type MaterialUsageResult struct {
	TotalWoodVolume  float64 // 总木材用量 m³
	BeamWoodVolume   float64 // 梁木材用量 m³
	PillarWoodVolume float64 // 立柱木材用量 m³
}

// ComparisonItem 对比项
type ComparisonItem struct {
	PlankType       string
	Description     string
	LiteratureRef   string
	Capacity        CapacityResult
	MaterialUsage   MaterialUsageResult
	Pros            []string
	Cons            []string
	LoadCapacityIdx float64 // 承载力指数（相对标准式）
	MaterialIdx     float64 // 材料用量指数（相对标准式，越低越好）
	SafetyIdx       float64 // 安全指数
	OverallScore    float64 // 综合评分
}
