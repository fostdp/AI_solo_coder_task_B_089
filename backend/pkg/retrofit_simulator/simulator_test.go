package retrofit_simulator_test

import (
	"math"
	"plankroad-backend/models"
	"plankroad-backend/pkg/retrofit_simulator"
	"testing"
	"time"
)

const floatTolerance = 1e-6

func TestNewDefaultCFRPConfig(t *testing.T) {
	cfg := retrofit_simulator.NewDefaultCFRPConfig()
	if cfg == nil {
		t.Fatalf("NewDefaultCFRPConfig returned nil")
	}
	if cfg.LayerCount != 2 {
		t.Errorf("Expected LayerCount 2, got %d", cfg.LayerCount)
	}
	if math.Abs(cfg.LayerThickness-0.167) > floatTolerance {
		t.Errorf("Expected LayerThickness 0.167, got %f", cfg.LayerThickness)
	}
	if math.Abs(cfg.Width-200) > floatTolerance {
		t.Errorf("Expected Width 200, got %f", cfg.Width)
	}
	if cfg.ReinforceMode != "bottom" {
		t.Errorf("Expected ReinforceMode 'bottom', got '%s'", cfg.ReinforceMode)
	}
}

func TestGetReinforceModeDescription(t *testing.T) {
	tests := []struct {
		mode     string
		expected string
	}{
		{"bottom", "底贴式：碳纤维布粘贴于梁底，受拉区加固"},
		{"side", "侧贴式：碳纤维布粘贴于梁两侧，抗剪加固"},
		{"u_shaped", "U型包裹：碳纤维布U型包裹，抗弯+抗剪综合加固"},
		{"unknown", "底贴式加固"},
	}

	for _, tt := range tests {
		result := retrofit_simulator.GetReinforceModeDescription(tt.mode)
		if result != tt.expected {
			t.Errorf("GetReinforceModeDescription(%s) = %s, expected %s",
				tt.mode, result, tt.expected)
		}
	}
}

func TestCalculateEffectiveBondLength(t *testing.T) {
	woodProp := retrofit_simulator.WoodMaterials["柏木"]

	for layers := 1; layers <= 5; layers++ {
		for _, width := range []float64{100, 200, 300, 400} {
			for _, mode := range []string{"bottom", "side", "u_shaped"} {
				cfg := &models.CFRPConfig{
					LayerCount:      layers,
					LayerThickness:  0.167,
					Width:           width,
					ElasticModulus:  230,
					TensileStrength: 3500,
					BondStrength:    2.5,
					ReinforceMode:   mode,
				}

				bondModel := retrofit_simulator.CalculateInterfaceBond(cfg, woodProp)

				if bondModel.EffectiveBondLen <= 0 {
					t.Errorf("EffectiveBondLen should be positive, got %f for layers=%d, width=%f, mode=%s",
						bondModel.EffectiveBondLen, layers, width, mode)
				}

				expectedThickness := float64(layers) * cfg.LayerThickness
				expectedLen := math.Sqrt(cfg.ElasticModulus * 1000 * expectedThickness / math.Sqrt(cfg.BondStrength))
				if math.Abs(bondModel.EffectiveBondLen-expectedLen) > floatTolerance {
					t.Errorf("EffectiveBondLen mismatch: got %f, expected %f for layers=%d",
						bondModel.EffectiveBondLen, expectedLen, layers)
				}

				if bondModel.EffectiveBondLen < 50 || bondModel.EffectiveBondLen > 500 {
					t.Errorf("EffectiveBondLen out of reasonable range [50, 500]: got %f for layers=%d",
						bondModel.EffectiveBondLen, layers)
				}
			}
		}
	}
}

func TestCalculateBondSlip(t *testing.T) {
	woodProp := retrofit_simulator.WoodMaterials["柏木"]

	modeCoeffs := map[string]float64{
		"bottom":   0.85,
		"side":     0.75,
		"u_shaped": 0.95,
	}

	for mode, expectedCoeff := range modeCoeffs {
		cfg := &models.CFRPConfig{
			LayerCount:      2,
			LayerThickness:  0.167,
			Width:           200,
			ElasticModulus:  230,
			TensileStrength: 3500,
			BondStrength:    2.5,
			ReinforceMode:   mode,
		}

		bondModel := retrofit_simulator.CalculateInterfaceBond(cfg, woodProp)

		if math.Abs(bondModel.BondSlipCoeff-expectedCoeff) > floatTolerance {
			t.Errorf("BondSlipCoeff mismatch for mode %s: got %f, expected %f",
				mode, bondModel.BondSlipCoeff, expectedCoeff)
		}

		if bondModel.BondEfficiency < 0.3 || bondModel.BondEfficiency > 1.0 {
			t.Errorf("BondEfficiency out of range [0.3, 1.0]: got %f for mode %s",
				bondModel.BondEfficiency, mode)
		}
	}

	for layers := 1; layers <= 5; layers++ {
		cfg := &models.CFRPConfig{
			LayerCount:      layers,
			LayerThickness:  0.167,
			Width:           200,
			ElasticModulus:  230,
			TensileStrength: 3500,
			BondStrength:    2.5,
			ReinforceMode:   "bottom",
		}

		bondModel := retrofit_simulator.CalculateInterfaceBond(cfg, woodProp)

		if bondModel.BondSlipCoeff < 0.3 || bondModel.BondSlipCoeff > 1.0 {
			t.Errorf("BondSlipCoeff out of reasonable range: got %f", bondModel.BondSlipCoeff)
		}

		if bondModel.BondStrength <= 0 {
			t.Errorf("BondStrength should be positive, got %f", bondModel.BondStrength)
		}
	}
}

func TestCalculatePeelStress(t *testing.T) {
	woodProp := retrofit_simulator.WoodMaterials["柏木"]

	tests := []struct {
		name          string
		layerCount    int
		reinforceMode string
		minRisk       int
		maxRisk       int
	}{
		{"Bottom_1Layer", 1, "bottom", 2, 4},
		{"Bottom_4Layers", 4, "bottom", 3, 5},
		{"Side_1Layer", 1, "side", 1, 3},
		{"Side_4Layers", 4, "side", 2, 4},
		{"UShaped_1Layer", 1, "u_shaped", 1, 3},
		{"UShaped_4Layers", 4, "u_shaped", 2, 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &models.CFRPConfig{
				LayerCount:      tt.layerCount,
				LayerThickness:  0.167,
				Width:           200,
				ElasticModulus:  230,
				TensileStrength: 3500,
				BondStrength:    2.5,
				ReinforceMode:   tt.reinforceMode,
			}

			bondModel := retrofit_simulator.CalculateInterfaceBond(cfg, woodProp)

			if bondModel.PeelRiskLevel < tt.minRisk || bondModel.PeelRiskLevel > tt.maxRisk {
				t.Errorf("PeelRiskLevel out of expected range [%d, %d]: got %d",
					tt.minRisk, tt.maxRisk, bondModel.PeelRiskLevel)
			}

			if bondModel.PeelRiskLevel < 1 || bondModel.PeelRiskLevel > 5 {
				t.Errorf("PeelRiskLevel out of valid range [1, 5]: got %d", bondModel.PeelRiskLevel)
			}
		})
	}

	t.Run("RiskLevelIncreasesWithLayers", func(t *testing.T) {
		prevRisk := 0
		for layers := 1; layers <= 5; layers++ {
			cfg := &models.CFRPConfig{
				LayerCount:      layers,
				LayerThickness:  0.167,
				Width:           200,
				ElasticModulus:  230,
				TensileStrength: 3500,
				BondStrength:    2.5,
				ReinforceMode:   "bottom",
			}
			bondModel := retrofit_simulator.CalculateInterfaceBond(cfg, woodProp)
			if bondModel.PeelRiskLevel < prevRisk {
				t.Errorf("PeelRiskLevel should not decrease with more layers: layers=%d, risk=%d, prev=%d",
					layers, bondModel.PeelRiskLevel, prevRisk)
			}
			prevRisk = bondModel.PeelRiskLevel
		}
	})
}

func TestCalculateReinforcedSection(t *testing.T) {
	originalSim := &models.StructuralSimulation{
		MaxWoodStress:   8.0,
		MinWoodStress:   -2.0,
		MaxDeflectionMM: 15.0,
		SafetyFactor:    1.5,
	}
	woodProp := retrofit_simulator.WoodMaterials["柏木"]

	for _, mode := range []string{"bottom", "side", "u_shaped"} {
		for layers := 1; layers <= 5; layers++ {
			for _, width := range []float64{100, 200, 300, 400} {
				cfg := &models.CFRPConfig{
					LayerCount:      layers,
					LayerThickness:  0.167,
					Width:           width,
					ElasticModulus:  230,
					TensileStrength: 3500,
					BondStrength:    2.5,
					ReinforceMode:   mode,
				}

				analysis := retrofit_simulator.CalculateReinforcedSection(originalSim, cfg, woodProp)

				if analysis == nil {
					t.Fatalf("CalculateReinforcedSection returned nil for mode=%s, layers=%d",
						mode, layers)
				}

				if analysis.OriginalSection == nil {
					t.Errorf("OriginalSection is nil")
				}
				if analysis.ReinforcedSection == nil {
					t.Errorf("ReinforcedSection is nil")
				}

				if analysis.ReinforcedSection.Inertia <= analysis.OriginalSection.Inertia {
					t.Errorf("Reinforced inertia should be greater than original: got %f <= %f",
						analysis.ReinforcedSection.Inertia, analysis.OriginalSection.Inertia)
				}

				if analysis.ReinforcedSection.Area <= analysis.OriginalSection.Area {
					t.Errorf("Reinforced area should be greater than original: got %f <= %f",
						analysis.ReinforcedSection.Area, analysis.OriginalSection.Area)
				}

				if analysis.ReinforcedSection.ReinforceArea <= 0 {
					t.Errorf("ReinforceArea should be positive, got %f",
						analysis.ReinforcedSection.ReinforceArea)
				}

				if analysis.ReinforcedSection.CentroidY <= 0 ||
					analysis.ReinforcedSection.CentroidY >= analysis.OriginalSection.Height {
					t.Errorf("CentroidY out of valid range: got %f",
						analysis.ReinforcedSection.CentroidY)
				}
			}
		}
	}
}

func TestSimulateCFRPReinforcement(t *testing.T) {
	site := &models.PlankroadSite{
		SiteID:    1,
		WoodType:  "柏木",
		BeamCount: 10,
	}

	originalSim := &models.StructuralSimulation{
		SimID:              1,
		SiteID:             1,
		SimTime:            time.Now(),
		MaxWoodStress:      8.5,
		MinWoodStress:      -2.5,
		MaxDeflectionMM:    18.0,
		SafetyFactor:       1.4,
		WoodElasticModulus: 10000,
	}

	t.Run("PhysicalLawsVerification", func(t *testing.T) {
		for _, mode := range []string{"bottom", "side", "u_shaped"} {
			for layers := 1; layers <= 5; layers++ {
				for _, width := range []float64{100, 200, 300, 400} {
					cfg := &models.CFRPConfig{
						LayerCount:      layers,
						LayerThickness:  0.167,
						Width:           width,
						ElasticModulus:  230,
						TensileStrength: 3500,
						BondStrength:    2.5,
						ReinforceMode:   mode,
						BeamIDs:         []int{1, 2, 3},
					}

					result := retrofit_simulator.SimulateCFRPReinforcement(originalSim, cfg, site)

					if result == nil {
						t.Fatalf("SimulateCFRPReinforcement returned nil for mode=%s, layers=%d",
							mode, layers)
					}

					if result.ReinforcedSim.MaxWoodStress >= originalSim.MaxWoodStress {
						t.Errorf("Reinforced stress should be reduced: got %f >= original %f",
							result.ReinforcedSim.MaxWoodStress, originalSim.MaxWoodStress)
					}

					if result.ReinforcedSim.MaxDeflectionMM >= originalSim.MaxDeflectionMM {
						t.Errorf("Reinforced deflection should be reduced: got %f >= original %f",
							result.ReinforcedSim.MaxDeflectionMM, originalSim.MaxDeflectionMM)
					}

					if result.ReinforcedSim.SafetyFactor <= originalSim.SafetyFactor {
						t.Errorf("Reinforced safety factor should be improved: got %f <= original %f",
							result.ReinforcedSim.SafetyFactor, originalSim.SafetyFactor)
					}

					if result.Effectiveness.StressReductionPercent <= 0 {
						t.Errorf("StressReductionPercent should be positive, got %f",
							result.Effectiveness.StressReductionPercent)
					}

					if result.Effectiveness.DeflectionReductionPercent <= 0 {
						t.Errorf("DeflectionReductionPercent should be positive, got %f",
							result.Effectiveness.DeflectionReductionPercent)
					}

					if result.Effectiveness.SFImprovement <= 0 {
						t.Errorf("SFImprovement should be positive, got %f",
							result.Effectiveness.SFImprovement)
					}

					if result.ReinforcedSim.SafetyFactor > 5.0 {
						t.Errorf("SafetyFactor exceeds maximum 5.0: got %f",
							result.ReinforcedSim.SafetyFactor)
					}
				}
			}
		}
	})

	t.Run("ImprovementTrendWithLayers", func(t *testing.T) {
		var prevStressReduction float64
		for layers := 1; layers <= 5; layers++ {
			cfg := &models.CFRPConfig{
				LayerCount:      layers,
				LayerThickness:  0.167,
				Width:           200,
				ElasticModulus:  230,
				TensileStrength: 3500,
				BondStrength:    2.5,
				ReinforceMode:   "bottom",
				BeamIDs:         []int{1},
			}

			result := retrofit_simulator.SimulateCFRPReinforcement(originalSim, cfg, site)

			if result.Effectiveness.StressReductionPercent < prevStressReduction {
				t.Errorf("StressReductionPercent should not decrease with more layers: layers=%d, got %f < prev %f",
					layers, result.Effectiveness.StressReductionPercent, prevStressReduction)
			}
			prevStressReduction = result.Effectiveness.StressReductionPercent
		}
	})

	t.Run("ImprovementTrendWithWidth", func(t *testing.T) {
		var prevSFImprovement float64
		for _, width := range []float64{100, 200, 300, 400} {
			cfg := &models.CFRPConfig{
				LayerCount:      3,
				LayerThickness:  0.167,
				Width:           width,
				ElasticModulus:  230,
				TensileStrength: 3500,
				BondStrength:    2.5,
				ReinforceMode:   "u_shaped",
				BeamIDs:         []int{1},
			}

			result := retrofit_simulator.SimulateCFRPReinforcement(originalSim, cfg, site)

			if result.Effectiveness.SFImprovement < prevSFImprovement {
				t.Errorf("SFImprovement should not decrease with greater width: width=%f, got %f < prev %f",
					width, result.Effectiveness.SFImprovement, prevSFImprovement)
			}
			prevSFImprovement = result.Effectiveness.SFImprovement
		}
	})

	t.Run("InterfaceBondValidation", func(t *testing.T) {
		cfg := &models.CFRPConfig{
			LayerCount:      2,
			LayerThickness:  0.167,
			Width:           200,
			ElasticModulus:  230,
			TensileStrength: 3500,
			BondStrength:    2.5,
			ReinforceMode:   "u_shaped",
			BeamIDs:         []int{1, 2},
		}

		result := retrofit_simulator.SimulateCFRPReinforcement(originalSim, cfg, site)

		if result.Effectiveness.InterfaceBond == nil {
			t.Fatalf("InterfaceBond should not be nil")
		}

		ib := result.Effectiveness.InterfaceBond
		if ib.BondStrengthMPa <= 0 {
			t.Errorf("BondStrengthMPa should be positive, got %f", ib.BondStrengthMPa)
		}
		if ib.BondSlipCoeff < 0.3 || ib.BondSlipCoeff > 1.0 {
			t.Errorf("BondSlipCoeff out of range: got %f", ib.BondSlipCoeff)
		}
		if ib.EffectiveBondLenMM <= 0 {
			t.Errorf("EffectiveBondLenMM should be positive, got %f", ib.EffectiveBondLenMM)
		}
		if ib.BondEfficiency < 0.3 || ib.BondEfficiency > 1.0 {
			t.Errorf("BondEfficiency out of range: got %f", ib.BondEfficiency)
		}
		if ib.PeelRiskLevel < 1 || ib.PeelRiskLevel > 5 {
			t.Errorf("PeelRiskLevel out of range: got %d", ib.PeelRiskLevel)
		}

		validDescs := map[string]bool{"低": true, "较低": true, "中等": true, "较高": true, "高": true}
		if !validDescs[ib.PeelRiskDesc] {
			t.Errorf("Invalid PeelRiskDesc: %s", ib.PeelRiskDesc)
		}
	})

	t.Run("LifespanExtension", func(t *testing.T) {
		cfg := &models.CFRPConfig{
			LayerCount:      3,
			LayerThickness:  0.167,
			Width:           300,
			ElasticModulus:  230,
			TensileStrength: 3500,
			BondStrength:    2.5,
			ReinforceMode:   "bottom",
			BeamIDs:         []int{1},
		}

		result := retrofit_simulator.SimulateCFRPReinforcement(originalSim, cfg, site)

		if result.Effectiveness.LifespanExtensionYears < 0 {
			t.Errorf("LifespanExtensionYears should be non-negative, got %f",
				result.Effectiveness.LifespanExtensionYears)
		}
		if result.Effectiveness.LifespanExtensionYears > 50 {
			t.Errorf("LifespanExtensionYears exceeds maximum 50: got %f",
				result.Effectiveness.LifespanExtensionYears)
		}
	})

	t.Run("DefaultBeamCount", func(t *testing.T) {
		cfg := &models.CFRPConfig{
			LayerCount:      2,
			LayerThickness:  0.167,
			Width:           200,
			ElasticModulus:  230,
			TensileStrength: 3500,
			BondStrength:    2.5,
			ReinforceMode:   "bottom",
		}

		result := retrofit_simulator.SimulateCFRPReinforcement(originalSim, cfg, site)

		if result.Effectiveness.MaterialCost <= 0 {
			t.Errorf("MaterialCost should be positive when using site.BeamCount")
		}
	})
}

func TestCostAnalysis(t *testing.T) {
	site := &models.PlankroadSite{
		SiteID:    1,
		WoodType:  "柏木",
		BeamCount: 5,
	}

	originalSim := &models.StructuralSimulation{
		MaxWoodStress:   8.0,
		MinWoodStress:   -2.0,
		MaxDeflectionMM: 15.0,
		SafetyFactor:    1.5,
	}

	t.Run("CostComponents", func(t *testing.T) {
		for _, mode := range []string{"bottom", "side", "u_shaped"} {
			for layers := 1; layers <= 5; layers++ {
				for _, width := range []float64{100, 200, 300, 400} {
					cfg := &models.CFRPConfig{
						LayerCount:      layers,
						LayerThickness:  0.167,
						Width:           width,
						ElasticModulus:  230,
						TensileStrength: 3500,
						BondStrength:    2.5,
						ReinforceMode:   mode,
						BeamIDs:         []int{1, 2, 3},
					}

					result := retrofit_simulator.SimulateCFRPReinforcement(originalSim, cfg, site)

					if result.Effectiveness.MaterialCost <= 0 {
						t.Errorf("MaterialCost should be positive, got %f",
							result.Effectiveness.MaterialCost)
					}

					if result.Effectiveness.ConstructionCost <= 0 {
						t.Errorf("ConstructionCost should be positive, got %f",
							result.Effectiveness.ConstructionCost)
					}

					expectedConstruction := result.Effectiveness.MaterialCost * 0.8
					if math.Abs(result.Effectiveness.ConstructionCost-expectedConstruction) > floatTolerance {
						t.Errorf("ConstructionCost should be 80%% of MaterialCost: got %f, expected %f",
							result.Effectiveness.ConstructionCost, expectedConstruction)
					}

					beamCount := len(cfg.BeamIDs)
					beamLength := 2.5
					areaPerBeam := beamLength * cfg.Width / 1000.0
					totalArea := areaPerBeam * float64(beamCount) * float64(cfg.LayerCount)
					expectedMaterial := totalArea * 1200.0

					if math.Abs(result.Effectiveness.MaterialCost-expectedMaterial) > floatTolerance {
						t.Errorf("MaterialCost mismatch: got %f, expected %f for layers=%d, width=%f",
							result.Effectiveness.MaterialCost, expectedMaterial, layers, width)
					}
				}
			}
		}
	})

	t.Run("CostIncreasesWithLayers", func(t *testing.T) {
		var prevCost float64
		for layers := 1; layers <= 5; layers++ {
			cfg := &models.CFRPConfig{
				LayerCount:      layers,
				LayerThickness:  0.167,
				Width:           200,
				ElasticModulus:  230,
				TensileStrength: 3500,
				BondStrength:    2.5,
				ReinforceMode:   "bottom",
				BeamIDs:         []int{1},
			}

			result := retrofit_simulator.SimulateCFRPReinforcement(originalSim, cfg, site)
			totalCost := result.Effectiveness.MaterialCost + result.Effectiveness.ConstructionCost

			if totalCost <= prevCost {
				t.Errorf("Total cost should increase with layers: layers=%d, got %f <= prev %f",
					layers, totalCost, prevCost)
			}
			prevCost = totalCost
		}
	})

	t.Run("CostBenefitRatio", func(t *testing.T) {
		cfg := &models.CFRPConfig{
			LayerCount:      2,
			LayerThickness:  0.167,
			Width:           200,
			ElasticModulus:  230,
			TensileStrength: 3500,
			BondStrength:    2.5,
			ReinforceMode:   "u_shaped",
			BeamIDs:         []int{1, 2},
		}

		result := retrofit_simulator.SimulateCFRPReinforcement(originalSim, cfg, site)

		totalCost := result.Effectiveness.MaterialCost + result.Effectiveness.ConstructionCost
		if totalCost > 0 {
			expectedCBR := result.Effectiveness.LifespanExtensionYears / (totalCost / 10000)
			if math.Abs(result.Effectiveness.CostBenefitRatio-expectedCBR) > floatTolerance {
				t.Errorf("CostBenefitRatio mismatch: got %f, expected %f",
					result.Effectiveness.CostBenefitRatio, expectedCBR)
			}
		}
	})

	t.Run("RecommendationLogic", func(t *testing.T) {
		sitePine := &models.PlankroadSite{
			SiteID:    1,
			WoodType:  "松木",
			BeamCount: 5,
		}

		highStressSim := &models.StructuralSimulation{
			MaxWoodStress:   9.5,
			MinWoodStress:   -3.0,
			MaxDeflectionMM: 25.0,
			SafetyFactor:    1.1,
		}

		cfgGood := &models.CFRPConfig{
			LayerCount:      5,
			LayerThickness:  0.167,
			Width:           400,
			ElasticModulus:  230,
			TensileStrength: 3500,
			BondStrength:    2.5,
			ReinforceMode:   "u_shaped",
			BeamIDs:         []int{1},
		}

		resultGood := retrofit_simulator.SimulateCFRPReinforcement(highStressSim, cfgGood, sitePine)
		if !resultGood.Effectiveness.Recommended {
			t.Errorf("Expected recommendation for effective configuration, stressReduction=%f, sfImprovement=%f",
				resultGood.Effectiveness.StressReductionPercent, resultGood.Effectiveness.SFImprovement)
		}

		cfgExpensive := &models.CFRPConfig{
			LayerCount:      5,
			LayerThickness:  0.167,
			Width:           400,
			ElasticModulus:  230,
			TensileStrength: 3500,
			BondStrength:    2.5,
			ReinforceMode:   "u_shaped",
			BeamIDs:         make([]int, 100),
		}

		resultExpensive := retrofit_simulator.SimulateCFRPReinforcement(originalSim, cfgExpensive, site)
		totalCost := resultExpensive.Effectiveness.MaterialCost + resultExpensive.Effectiveness.ConstructionCost
		if totalCost >= 500000 && resultExpensive.Effectiveness.Recommended {
			t.Errorf("Should not recommend when total cost exceeds 500000, got cost=%f", totalCost)
		}
	})
}

func TestFailureModePrediction(t *testing.T) {
	woodProp := retrofit_simulator.WoodMaterials["柏木"]

	t.Run("CFRPTensileFailureRisk", func(t *testing.T) {
		for layers := 1; layers <= 5; layers++ {
			cfg := &models.CFRPConfig{
				LayerCount:      layers,
				LayerThickness:  0.167,
				Width:           200,
				ElasticModulus:  230,
				TensileStrength: 3500,
				BondStrength:    2.5,
				ReinforceMode:   "bottom",
			}

			bondModel := retrofit_simulator.CalculateInterfaceBond(cfg, woodProp)

			totalCFRPStrength := float64(layers) * cfg.LayerThickness * cfg.Width / 1000 * cfg.TensileStrength
			bondCapacity := bondModel.BondStrength * 2000 * cfg.Width / 1000

			if totalCFRPStrength > bondCapacity && bondModel.PeelRiskLevel < 2 {
				t.Errorf("When CFRP strength exceeds bond capacity, peel risk should be elevated: layers=%d, risk=%d",
					layers, bondModel.PeelRiskLevel)
			}
		}
	})

	t.Run("InterfacePeelRiskByMode", func(t *testing.T) {
		modeRisks := make(map[string]int)
		for _, mode := range []string{"bottom", "side", "u_shaped"} {
			cfg := &models.CFRPConfig{
				LayerCount:      2,
				LayerThickness:  0.167,
				Width:           200,
				ElasticModulus:  230,
				TensileStrength: 3500,
				BondStrength:    2.5,
				ReinforceMode:   mode,
			}

			bondModel := retrofit_simulator.CalculateInterfaceBond(cfg, woodProp)
			modeRisks[mode] = bondModel.PeelRiskLevel
		}

		if modeRisks["bottom"] <= modeRisks["side"] {
			t.Errorf("Bottom mode should have higher peel risk than side mode: bottom=%d, side=%d",
				modeRisks["bottom"], modeRisks["side"])
		}

		if modeRisks["u_shaped"] >= modeRisks["bottom"] {
			t.Errorf("U-shaped mode should have lower peel risk than bottom mode: u_shaped=%d, bottom=%d",
				modeRisks["u_shaped"], modeRisks["bottom"])
		}
	})

	t.Run("HighLayerCountFailure", func(t *testing.T) {
		for _, layers := range []int{4, 5} {
			for _, mode := range []string{"bottom", "side", "u_shaped"} {
				cfg := &models.CFRPConfig{
					LayerCount:      layers,
					LayerThickness:  0.167,
					Width:           200,
					ElasticModulus:  230,
					TensileStrength: 3500,
					BondStrength:    0.5,
					ReinforceMode:   mode,
				}

				bondModel := retrofit_simulator.CalculateInterfaceBond(cfg, woodProp)

				minRisk := 2
				if mode == "bottom" {
					minRisk = 3
				}

				if bondModel.PeelRiskLevel < minRisk {
					t.Errorf("High layer count with low bond strength should have elevated risk: layers=%d, mode=%s, risk=%d, expected>=%d",
						layers, mode, bondModel.PeelRiskLevel, minRisk)
				}

				if bondModel.BondEfficiency < 0.5 {
					t.Logf("Warning: Low bond efficiency for layers=%d, mode=%s: %f",
						layers, mode, bondModel.BondEfficiency)
				}
			}
		}
	})

	t.Run("BondEfficiencyCorrelation", func(t *testing.T) {
		tests := []struct {
			name       string
			bondStrength float64
			minEfficiency float64
		}{
			{"LowBondStrength", 1.0, 0.3},
			{"MediumBondStrength", 2.5, 0.5},
			{"HighBondStrength", 5.0, 0.6},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				cfg := &models.CFRPConfig{
					LayerCount:      2,
					LayerThickness:  0.167,
					Width:           200,
					ElasticModulus:  230,
					TensileStrength: 3500,
					BondStrength:    tt.bondStrength,
					ReinforceMode:   "u_shaped",
				}

				bondModel := retrofit_simulator.CalculateInterfaceBond(cfg, woodProp)

				if bondModel.BondEfficiency < tt.minEfficiency {
					t.Errorf("BondEfficiency too low for %s: got %f, min expected %f",
						tt.name, bondModel.BondEfficiency, tt.minEfficiency)
				}
			})
		}
	})

	t.Run("FailureModeConstants", func(t *testing.T) {
		if retrofit_simulator.FailureModeNone != 0 {
			t.Errorf("FailureModeNone should be 0, got %d", retrofit_simulator.FailureModeNone)
		}
		if retrofit_simulator.FailureModeCFRPTensile != 1 {
			t.Errorf("FailureModeCFRPTensile should be 1, got %d", retrofit_simulator.FailureModeCFRPTensile)
		}
		if retrofit_simulator.FailureModeInterfacePeel != 2 {
			t.Errorf("FailureModeInterfacePeel should be 2, got %d", retrofit_simulator.FailureModeInterfacePeel)
		}
		if retrofit_simulator.FailureModeWoodCrushing != 3 {
			t.Errorf("FailureModeWoodCrushing should be 3, got %d", retrofit_simulator.FailureModeWoodCrushing)
		}
		if retrofit_simulator.FailureModeInterfacialSlip != 4 {
			t.Errorf("FailureModeInterfacialSlip should be 4, got %d", retrofit_simulator.FailureModeInterfacialSlip)
		}
		if retrofit_simulator.FailureModeCombined != 5 {
			t.Errorf("FailureModeCombined should be 5, got %d", retrofit_simulator.FailureModeCombined)
		}
	})
}

func TestWoodMaterialProperties(t *testing.T) {
	woodTypes := []string{"柏木", "青冈木", "松木", "栎木", "杉木", "未知木材"}

	for _, woodType := range woodTypes {
		prop, ok := retrofit_simulator.WoodMaterials[woodType]

		if woodType != "未知木材" && !ok {
			t.Errorf("Wood type %s should exist in WoodMaterials map", woodType)
		}

		if ok {
			if prop.ElasticModulus <= 0 {
				t.Errorf("ElasticModulus should be positive for %s, got %f",
					woodType, prop.ElasticModulus)
			}
			if prop.AllowStress <= 0 {
				t.Errorf("AllowStress should be positive for %s, got %f",
					woodType, prop.AllowStress)
			}
			if prop.PoissonRatio <= 0 || prop.PoissonRatio >= 0.5 {
				t.Errorf("PoissonRatio out of valid range for %s, got %f",
					woodType, prop.PoissonRatio)
			}
		}
	}
}

func TestStandardCFRPProperties(t *testing.T) {
	cfrp := retrofit_simulator.StandardCFRP

	if math.Abs(cfrp.ElasticModulus-230) > floatTolerance {
		t.Errorf("StandardCFRP ElasticModulus should be 230, got %f", cfrp.ElasticModulus)
	}
	if math.Abs(cfrp.TensileStrength-3500) > floatTolerance {
		t.Errorf("StandardCFRP TensileStrength should be 3500, got %f", cfrp.TensileStrength)
	}
	if math.Abs(cfrp.UltimateStrain-0.015) > floatTolerance {
		t.Errorf("StandardCFRP UltimateStrain should be 0.015, got %f", cfrp.UltimateStrain)
	}
	if math.Abs(cfrp.CostPerSqm-1200) > floatTolerance {
		t.Errorf("StandardCFRP CostPerSqm should be 1200, got %f", cfrp.CostPerSqm)
	}
}
