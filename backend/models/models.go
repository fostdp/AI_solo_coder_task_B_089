package models

import (
	"encoding/json"
	"time"
)

type PlankroadSite struct {
	SiteID          int       `json:"site_id" db:"site_id"`
	SiteName        string    `json:"site_name" db:"site_name"`
	Region          string    `json:"region" db:"region"`
	Elevation       float64   `json:"elevation" db:"elevation"`
	ConstructionEra string    `json:"construction_era" db:"construction_era"`
	TotalLength     float64   `json:"total_length" db:"total_length"`
	BeamCount       int       `json:"beam_count" db:"beam_count"`
	RockType        string    `json:"rock_type" db:"rock_type"`
	WoodType        string    `json:"wood_type" db:"wood_type"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`

	// 新增：栈道形式扩展字段（兼容原有数据，默认为standard标准式）
	PlankType       string    `json:"plank_type,omitempty" db:"plank_type"` // standard, no_pillar, cliff_hugging
	HasPillar       bool      `json:"has_pillar,omitempty" db:"has_pillar"`
	CliffAngle      float64   `json:"cliff_angle,omitempty" db:"cliff_angle"`
	BeamInsertDepth float64   `json:"beam_insert_depth,omitempty" db:"beam_insert_depth"`
}

// ============================================
// 新增：栈道形式枚举
// ============================================
const (
	PlankTypeStandard     = "standard"      // 标准式：横梁+立柱
	PlankTypeNoPillar     = "no_pillar"     // 无柱式：仅横梁悬挑
	PlankTypeCliffHugging = "cliff_hugging" // 依崖式：贴崖修建
)

// ============================================
// 新增：栈道形式结构对比模型
// ============================================
type PlankTypeComparison struct {
	CompareID        int                     `json:"compare_id"`
	SiteID           int                     `json:"site_id"`
	BaseType         string                  `json:"base_type"`
	CompareTypes     []string                `json:"compare_types"`
	Simulations      map[string]*StructuralSimulation `json:"simulations"` // 每种形式的仿真结果
	ComparisonResult *PlankCompareResult     `json:"comparison_result"`
	CreatedAt        time.Time               `json:"created_at"`
}

type PlankCompareResult struct {
	BestType      string                     `json:"best_type"`
	StressRatio   map[string]float64         `json:"stress_ratio"`    // 相对于标准式的应力比
	DeflectionRatio map[string]float64       `json:"deflection_ratio"`
	SFComparison  map[string]float64         `json:"sf_comparison"`
	MaterialUsage map[string]float64         `json:"material_usage"`  // 木材用量
	Advantages    map[string][]string        `json:"advantages"`
	Disadvantages map[string][]string        `json:"disadvantages"`
}

// ============================================
// 新增：现代悬索桥跨时代对比模型
// ============================================
type EraComparison struct {
	CompareID       int                  `json:"compare_id"`
	AncientBridge   *AncientBridgeModel  `json:"ancient_bridge"`
	ModernBridge    *ModernBridgeModel   `json:"modern_bridge"`
	Span            float64              `json:"span"`
	ComparisonData  *EraCompareData      `json:"comparison_data"`
	CreatedAt       time.Time            `json:"created_at"`
}

type AncientBridgeModel struct {
	Type           string  `json:"type"` // plank_road
	PlankType      string  `json:"plank_type"`
	MaterialWood   string  `json:"material_wood"`
	MaterialRock   string  `json:"material_rock"`
	MaxSpan        float64 `json:"max_span"`
	MaxWoodStress  float64 `json:"max_wood_stress"`
	MaxRockStress  float64 `json:"max_rock_stress"`
	SafetyFactor   float64 `json:"safety_factor"`
	DeflectionMM   float64 `json:"deflection_mm"`
	ConstructionYear int   `json:"construction_year"`
}

type ModernBridgeModel struct {
	Type           string  `json:"type"` // suspension, cable_stayed, box_girder
	MainMaterial   string  `json:"main_material"` // steel, concrete, composite
	MaxSpan        float64 `json:"max_span"`
	CableStrength  float64 `json:"cable_strength_mpa"`
	DeckStrength   float64 `json:"deck_strength_mpa"`
	MaxStress      float64 `json:"max_stress"`
	SafetyFactor   float64 `json:"safety_factor"`
	DeflectionMM   float64 `json:"deflection_mm"`
	ConstructionYear int   `json:"construction_year"`
}

type EraCompareData struct {
	SpanRatio            float64 `json:"span_ratio"`             // 现代/古代跨度比
	StrengthRatio        float64 `json:"strength_ratio"`         // 强度比
	MaterialEfficiency   float64 `json:"material_efficiency"`    // 材料效率(承载力/自重)
	SafetyMarginRatio    float64 `json:"safety_margin_ratio"`    // 安全储备比
	ConstructionDifficulty int    `json:"construction_difficulty_ancient"` // 古代施工难度1-10
	ModernDifficulty     int     `json:"construction_difficulty_modern"`  // 现代施工难度1-10
	DurabilityYears      map[string]float64 `json:"durability_years"`
	CostRatio            float64 `json:"cost_ratio"`
	TechnologicalLeap    string  `json:"technological_leap"`     // 技术跨越描述
}

// ============================================
// 新增：碳纤维加固效果仿真模型
// ============================================
type CFRPReinforcement struct {
	ReinforceID    int                  `json:"reinforce_id"`
	SiteID         int                  `json:"site_id"`
	OriginalSim    *StructuralSimulation `json:"original_simulation"`
	ReinforcedSim  *StructuralSimulation `json:"reinforced_simulation"`
	CFRPConfig     *CFRPConfig          `json:"cfrp_config"`
	Effectiveness  *CFRPEffectiveness   `json:"effectiveness"`
	CreatedAt      time.Time            `json:"created_at"`
}

type CFRPConfig struct {
	LayerCount      int     `json:"layer_count"`       // 碳纤维层数
	LayerThickness  float64 `json:"layer_thickness_mm"` // 每层厚度mm
	Width           float64 `json:"width_mm"`          // 碳纤维布宽度mm
	ElasticModulus  float64 `json:"elastic_modulus_gpa"` // 弹性模量GPa
	TensileStrength float64 `json:"tensile_strength_mpa"` // 抗拉强度MPa
	BondStrength    float64 `json:"bond_strength_mpa"`   // 粘结强度MPa
	ReinforceMode   string  `json:"reinforce_mode"`     // bottom, side, u_shaped
	BeamIDs         []int   `json:"beam_ids"`           // 加固的梁号
}

type CFRPInterfaceBond struct {
	BondStrengthMPa    float64 `json:"bond_strength_mpa"`
	BondSlipCoeff      float64 `json:"bond_slip_coeff"`
	EffectiveBondLenMM float64 `json:"effective_bond_len_mm"`
	BondEfficiency     float64 `json:"bond_efficiency"`
	PeelRiskLevel      int     `json:"peel_risk_level"`
	PeelRiskDesc       string  `json:"peel_risk_desc"`
}

type CFRPEffectiveness struct {
	StressReductionPercent    float64          `json:"stress_reduction_percent"`    // 应力降低百分比
	DeflectionReductionPercent float64          `json:"deflection_reduction_percent"` // 挠度降低百分比
	SFImprovement             float64          `json:"sf_improvement"`              // 安全系数提升值
	CrackWidthReduction       float64          `json:"crack_width_reduction_percent"`
	LifespanExtensionYears    float64          `json:"lifespan_extension_years"`
	MaterialCost              float64          `json:"material_cost_yuan"`
	ConstructionCost          float64          `json:"construction_cost_yuan"`
	CostBenefitRatio          float64          `json:"cost_benefit_ratio"`
	Recommended               bool             `json:"recommended"`
	InterfaceBond             *CFRPInterfaceBond `json:"interface_bond,omitempty"`
}

// ============================================
// 新增：虚拟漫游数据模型
// ============================================
type VirtualWalkPath struct {
	PathID    int         `json:"path_id"`
	SiteID    int         `json:"site_id"`
	Waypoints []Waypoint  `json:"waypoints"`
	Duration  float64     `json:"duration_seconds"`
	Length    float64     `json:"length_meters"`
	HasAudio  bool        `json:"has_audio"`
	StoryPoints []StoryPoint `json:"story_points"`
}

type Waypoint struct {
	X            float64   `json:"x"`
	Y            float64   `json:"y"`
	Z            float64   `json:"z"`
	LookAtX      float64   `json:"look_at_x"`
	LookAtY      float64   `json:"look_at_y"`
	LookAtZ      float64   `json:"look_at_z"`
	FOV          float64   `json:"fov,omitempty"`
	MoveSpeed    float64   `json:"move_speed,omitempty"`
	IsNarrow     bool      `json:"is_narrow,omitempty"`    // 是否为窄道，增加惊险感
	HeightAboveGround float64 `json:"height_above_ground,omitempty"` // 距地面高度
}

type StoryPoint struct {
	TimeOffset  float64 `json:"time_offset"`
	Title       string  `json:"title"`
	Content     string  `json:"content"`
	AudioFile   string  `json:"audio_file,omitempty"`
	PositionID  int     `json:"position_id"`
}

type SensorReading struct {
	Time              time.Time `json:"time" db:"time"`
	SiteID            int       `json:"site_id" db:"site_id"`
	BeamID            int       `json:"beam_id" db:"beam_id"`
	BeamStrainTop     float64   `json:"beam_strain_top" db:"beam_strain_top"`
	BeamStrainBottom  float64   `json:"beam_strain_bottom" db:"beam_strain_bottom"`
	BeamStrainSide    float64   `json:"beam_strain_side" db:"beam_strain_side"`
	RockCrackWidth1   float64   `json:"rock_crack_width_1" db:"rock_crack_width_1"`
	RockCrackWidth2   float64   `json:"rock_crack_width_2" db:"rock_crack_width_2"`
	RockCrackWidth3   float64   `json:"rock_crack_width_3" db:"rock_crack_width_3"`
	Temperature       float64   `json:"temperature" db:"temperature"`
	Humidity          float64   `json:"humidity" db:"humidity"`
	Rainfall          float64   `json:"rainfall" db:"rainfall"`
	AvgStrain         float64   `json:"avg_strain,omitempty" db:"avg_strain"`
	MaxCrackWidth     float64   `json:"max_crack_width,omitempty" db:"max_crack_width"`
	StrainAlarm       bool      `json:"strain_alarm,omitempty" db:"strain_alarm"`
	CrackAlarm        bool      `json:"crack_alarm,omitempty" db:"crack_alarm"`
}

type StructuralSimulation struct {
	SimID              int             `json:"sim_id" db:"sim_id"`
	SiteID             int             `json:"site_id" db:"site_id"`
	SimTime            time.Time       `json:"sim_time" db:"sim_time"`
	WoodElasticModulus float64         `json:"wood_elastic_modulus" db:"wood_elastic_modulus"`
	RockElasticModulus float64         `json:"rock_elastic_modulus" db:"rock_elastic_modulus"`
	WoodPoissonRatio   float64         `json:"wood_poisson_ratio" db:"wood_poisson_ratio"`
	RockPoissonRatio   float64         `json:"rock_poisson_ratio" db:"rock_poisson_ratio"`
	DeadLoad           float64         `json:"dead_load" db:"dead_load"`
	LiveLoad           float64         `json:"live_load" db:"live_load"`
	ThermalLoad        float64         `json:"thermal_load" db:"thermal_load"`
	MaxWoodStress      float64         `json:"max_wood_stress" db:"max_wood_stress"`
	MinWoodStress      float64         `json:"min_wood_stress" db:"min_wood_stress"`
	MaxRockStress      float64         `json:"max_rock_stress" db:"max_rock_stress"`
	MinRockStress      float64         `json:"min_rock_stress" db:"min_rock_stress"`
	MaxDeflectionMM    float64         `json:"max_deflection_mm" db:"max_deflection_mm"`
	MaxDisplacement    float64         `json:"max_displacement" db:"-"`
	SafetyFactor       float64         `json:"safety_factor" db:"safety_factor"`
	Iterations         int             `json:"iterations" db:"-"`
	ResidualNorm       float64         `json:"residual_norm" db:"-"`
	Converged          bool            `json:"converged" db:"-"`
	ContactPairs       int             `json:"contact_pairs" db:"-"`
	SlidingPairs       int             `json:"sliding_pairs" db:"-"`
	SeparatedPairs     int             `json:"separated_pairs" db:"-"`
	ComputeTimeMs      int64           `json:"compute_time_ms" db:"-"`
	Nodes              []FEMNode       `json:"nodes,omitempty" db:"-"`
	Elements           []FEMElement    `json:"elements,omitempty" db:"-"`
	ElementData        json.RawMessage `json:"element_data,omitempty" db:"element_data"`
	CreatedAt          time.Time       `json:"created_at,omitempty" db:"created_at"`
}

type FEMNode struct {
	ID        int       `json:"id"`
	X         float64   `json:"x"`
	Y         float64   `json:"y"`
	Z         float64   `json:"z"`
	Material  string    `json:"material"`
	StressXX  float64   `json:"stress_xx"`
	StressYY  float64   `json:"stress_yy"`
	StressZZ  float64   `json:"stress_zz"`
	StressXY  float64   `json:"stress_xy"`
	VonMises  float64   `json:"von_mises"`
	DisplacementX float64 `json:"dx"`
	DisplacementY float64 `json:"dy"`
	DisplacementZ float64 `json:"dz"`
}

type FEMElement struct {
	ID      int       `json:"id"`
	NodeIDs [4]int    `json:"node_ids"`
	Material string    `json:"material"`
	Stress  float64   `json:"stress"`
	Strain  float64   `json:"strain"`
}

type WeatheringAssessment struct {
	AssessID           int             `json:"assess_id" db:"assess_id"`
	SiteID             int             `json:"site_id" db:"site_id"`
	AssessTime         time.Time       `json:"assess_time" db:"assess_time"`
	FreezeThawCycles   int             `json:"freeze_thaw_cycles" db:"freeze_thaw_cycles"`
	CurrentCrackDepth  float64         `json:"current_crack_depth" db:"current_crack_depth"`
	CrackPropagationRate float64       `json:"crack_propagation_rate" db:"crack_propagation_rate"`
	WeatheringGrade    string          `json:"weathering_grade" db:"weathering_grade"`
	WoodDecayRate      float64         `json:"wood_decay_rate" db:"wood_decay_rate"`
	RockErosionRate    float64         `json:"rock_erosion_rate" db:"rock_erosion_rate"`
	PredictedLifespan  float64         `json:"predicted_lifespan" db:"predicted_lifespan"`
	RemainingLifespan  float64         `json:"remaining_lifespan" db:"remaining_lifespan"`
	Confidence         float64         `json:"confidence" db:"confidence"`
	DetailData         json.RawMessage `json:"detail_data,omitempty" db:"detail_data"`
	CreatedAt          time.Time       `json:"created_at,omitempty" db:"created_at"`
}

type AlarmEvent struct {
	AlarmID        int64     `json:"alarm_id" db:"alarm_id"`
	Time           time.Time `json:"time" db:"time"`
	SiteID         int       `json:"site_id" db:"site_id"`
	BeamID         int       `json:"beam_id,omitempty" db:"beam_id"`
	AlarmType      string    `json:"alarm_type" db:"alarm_type"`
	AlarmLevel     string    `json:"alarm_level" db:"alarm_level"`
	MetricName     string    `json:"metric_name,omitempty" db:"metric_name"`
	CurrentValue   float64   `json:"current_value,omitempty" db:"current_value"`
	ThresholdValue float64   `json:"threshold_value,omitempty" db:"threshold_value"`
	Description    string    `json:"description" db:"description"`
	Severity       int       `json:"severity,omitempty" db:"severity"`
	Acknowledged   bool      `json:"acknowledged,omitempty" db:"acknowledged"`
	Resolved       bool      `json:"resolved,omitempty" db:"resolved"`
	MQTTPublished  bool      `json:"mqtt_published,omitempty" db:"mqtt_published"`
	CreatedAt      time.Time `json:"created_at,omitempty" db:"created_at"`
}

type AlarmThreshold struct {
	ThresholdID       int     `json:"threshold_id" db:"threshold_id"`
	SiteID            int     `json:"site_id" db:"site_id"`
	StrainWarning     float64 `json:"strain_warning" db:"strain_warning"`
	StrainCritical    float64 `json:"strain_critical" db:"strain_critical"`
	CrackWarning      float64 `json:"crack_warning" db:"crack_warning"`
	CrackCritical     float64 `json:"crack_critical" db:"crack_critical"`
	CrackRateWarning  float64 `json:"crack_rate_warning" db:"crack_rate_warning"`
	CrackRateCritical float64 `json:"crack_rate_critical" db:"crack_rate_critical"`
	SFWarning         float64 `json:"sf_warning" db:"sf_warning"`
	SFCritical        float64 `json:"sf_critical" db:"sf_critical"`
}

type DailySummary struct {
	SiteID         int       `json:"site_id" db:"site_id"`
	BucketDay      time.Time `json:"bucket_day" db:"bucket_day"`
	ReadingCount   int64     `json:"reading_count" db:"reading_count"`
	AvgDailyStrain float64   `json:"avg_daily_strain" db:"avg_daily_strain"`
	MaxDailyStrain float64   `json:"max_daily_strain" db:"max_daily_strain"`
	AvgDailyCrack  float64   `json:"avg_daily_crack" db:"avg_daily_crack"`
	MaxDailyCrack  float64   `json:"max_daily_crack" db:"max_daily_crack"`
	AvgTemp        float64   `json:"avg_temp" db:"avg_temp"`
	MinTemp        float64   `json:"min_temp" db:"min_temp"`
	MaxTemp        float64   `json:"max_temp" db:"max_temp"`
	AvgHumidity    float64   `json:"avg_humidity" db:"avg_humidity"`
	AlarmCount     int64     `json:"alarm_count" db:"alarm_count"`
}
