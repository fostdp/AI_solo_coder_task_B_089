package era_comparator

// ModernBridgeType 现代桥梁类型
type ModernBridgeType struct {
	Type             string  // suspension, cable_stayed, box_girder
	Name             string
	MaxSpan          float64 // 最大跨度 m
	MainMaterial     string
	MaterialStrength float64 // MPa
	ElasticModulus   float64 // GPa
	Density          float64 // kg/m³
	TypicalYear      int     // 典型建造年代
}

// AncientBridgeTech 古代桥梁技术参数
type AncientBridgeTech struct {
	MaxSpan          float64
	MaterialStrength float64
	Year             int
	Description      string
}

// BridgeSpec 桥梁规范
type BridgeSpec struct {
	Code         string
	CodeFullName string
	SagSpanRatio float64 // 垂跨比
	DeckLoad     float64 // 桥面均布荷载 kN/m
	LiveLoad     float64 // 活载 kN/m²
	DeckWidth    float64 // 桥面宽度 m
	DeflectionLimitRatio float64 // 挠度限制 L/xxx
	SFMin        float64 // 最小安全系数
	SFMax        float64 // 最大安全系数
}

// ComparisonMetrics 对比指标
type ComparisonMetrics struct {
	SpanRatio              float64            // 跨度比 现代/古代
	StrengthRatio          float64            // 材料强度比
	MaterialEfficiency     float64            // 材料效率
	SafetyMarginRatio      float64            // 安全储备比
	ConstructionDifficulty map[string]float64 // 施工难度
	DurabilityYears        map[string]float64 // 耐久年限
	CostRatio             float64            // 成本比 现代/古代
	TechnologicalLeap     string             // 技术跨越描述
}

// ModernBridgeResult 现代桥梁计算结果
type ModernBridgeResult struct {
	Type             string
	MainMaterial     string
	MaxSpan          float64
	CableTension     float64 // 主缆拉力 kN
	CableArea        float64 // 主缆面积 m²
	CableStrength    float64 // 主缆应力 MPa
	DeckBendingMoment float64 // 加劲梁弯矩 kN·m
	DeckSectionModulus float64 // 加劲梁截面模量 m³
	DeckStrength     float64 // 加劲梁应力 MPa
	MaxStress        float64 // 最大工作应力 MPa
	SafetyFactor     float64 // 安全系数
	DeflectionMM     float64 // 挠度 mm
	ConstructionYear int
	Spec             BridgeSpec // 使用的规范
}

// AncientBridgeResult 古代桥梁计算结果
type AncientBridgeResult struct {
	Type             string
	PlankType        string
	MaterialWood     string
	MaterialRock     string
	MaxSpan          float64
	MaxWoodStress    float64
	MaxRockStress    float64
	SafetyFactor     float64
	DeflectionMM     float64
	ConstructionYear int
	Tech             AncientBridgeTech
}

// EraComparisonResult 跨时代对比完整结果
type EraComparisonResult struct {
	AncientBridge AncientBridgeResult
	ModernBridge  ModernBridgeResult
	Span          float64 // 对比用跨度
	Metrics       ComparisonMetrics
	BridgeTypes   map[string]ModernBridgeType
	AncientTechs  map[string]AncientBridgeTech
}
