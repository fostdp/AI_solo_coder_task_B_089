package retrofit_simulator

import (
	"plankroad-backend/models"
)

type MaterialProps struct {
	ElasticModulus   float64
	PoissonRatio     float64
	Density          float64
	Alpha            float64
	AllowStress      float64
	ContactStiffness float64
	FrictionCoeff    float64
}

type CFRPMaterial struct {
	ElasticModulus  float64
	TensileStrength float64
	UltimateStrain  float64
	Density         float64
	CostPerSqm      float64
}

type InterfaceBondModel struct {
	BondStrength     float64
	BondSlipCoeff    float64
	EffectiveBondLen float64
	BondEfficiency   float64
	PeelRiskLevel    int
}

type SectionProperties struct {
	Width          float64
	Height         float64
	Area           float64
	Inertia        float64
	CentroidY      float64
	ReinforceArea  float64
	EffectiveDepth float64
}

type ReinforcementAnalysis struct {
	OriginalSection   *SectionProperties
	ReinforcedSection *SectionProperties
	CFRPConfig        *models.CFRPConfig
	WoodProp          MaterialProps
	InterfaceModel    *InterfaceBondModel
}

type BondSlipCurve struct {
	Slip     float64
	BondStress float64
	Segment  string
}

type FailureMode int

const (
	FailureModeNone FailureMode = iota
	FailureModeCFRPTensile
	FailureModeInterfacePeel
	FailureModeWoodCrushing
	FailureModeInterfacialSlip
	FailureModeCombined
)

type CostAnalysisResult struct {
	MaterialCost      float64
	ConstructionCost  float64
	TotalCost         float64
	CostPerBeam       float64
	CostBenefitRatio  float64
	UnitCost          float64
	ROI               float64
}
