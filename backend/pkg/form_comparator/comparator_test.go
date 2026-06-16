package form_comparator

import (
	"math"
	"testing"

	"plankroad-backend/models"
)

func createTestSite() *models.PlankroadSite {
	return &models.PlankroadSite{
		SiteID:          1,
		SiteName:        "测试栈道遗址",
		TotalLength:     30.0,
		BeamCount:       15,
		HasPillar:       true,
		CliffAngle:      90.0,
		BeamInsertDepth: 0.8,
	}
}

func createWoodProps() MaterialProps {
	return MaterialProps{
		ElasticModulus: 10e9,
		PoissonRatio:   0.3,
		Density:        500.0,
		AllowStress:    15.0,
	}
}

func TestCalculatePlankCapacity(t *testing.T) {
	woodProp := createWoodProps()

	testCases := []struct {
		name      string
		plankType string
		cfg       PlankTypeConfig
	}{
		{
			name:      "标准式",
			plankType: models.PlankTypeStandard,
			cfg:       GetPlankTypeConfig(models.PlankTypeStandard),
		},
		{
			name:      "无柱式",
			plankType: models.PlankTypeNoPillar,
			cfg:       GetPlankTypeConfig(models.PlankTypeNoPillar),
		},
		{
			name:      "依崖式",
			plankType: models.PlankTypeCliffHugging,
			cfg:       GetPlankTypeConfig(models.PlankTypeCliffHugging),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := CalculatePlankCapacity(tc.cfg, woodProp)

			if result.MaxMoment <= 0 {
				t.Errorf("MaxMoment 应为正数，得到 %f", result.MaxMoment)
			}
			if result.MaxShear <= 0 {
				t.Errorf("MaxShear 应为正数，得到 %f", result.MaxShear)
			}
			if result.AllowLoad <= 0 {
				t.Errorf("AllowLoad 应为正数，得到 %f", result.AllowLoad)
			}

			h := 0.30
			b := 0.25
			I := b * math.Pow(h, 3) / 12.0
			W := I / (h / 2.0)
			expectedMoment := woodProp.AllowStress * 1e6 * W
			if math.Abs(result.MaxMoment-expectedMoment) > 1e-6 {
				t.Errorf("MaxMoment 计算错误，期望 %f，得到 %f", expectedMoment, result.MaxMoment)
			}

			L := tc.cfg.BeamLength
			var expectedAllowLoad float64
			switch tc.plankType {
			case models.PlankTypeStandard:
				expectedAllowLoad = 8 * expectedMoment / (L * L)
			case models.PlankTypeNoPillar:
				expectedAllowLoad = 2 * expectedMoment / (L * L)
			case models.PlankTypeCliffHugging:
				angleRad := tc.cfg.CliffAngle * math.Pi / 180.0
				sinAngle := math.Sin(angleRad)
				expectedAllowLoad = 8 * expectedMoment / (L * L) * sinAngle
			}

			if math.Abs(result.AllowLoad-expectedAllowLoad) > 1e-6 {
				t.Errorf("AllowLoad 计算错误，期望 %f，得到 %f", expectedAllowLoad, result.AllowLoad)
			}

			if result.MaxMoment < 1000 || result.MaxMoment > 100000 {
				t.Errorf("MaxMoment 超出合理范围 [1000, 100000]，得到 %f", result.MaxMoment)
			}
			if result.AllowLoad < 1000 || result.AllowLoad > 200000 {
				t.Errorf("AllowLoad 超出合理范围 [1000, 200000]，得到 %f", result.AllowLoad)
			}
		})
	}

	t.Run("极小梁长边界测试", func(t *testing.T) {
		cfg := PlankTypeConfig{
			Type:       models.PlankTypeStandard,
			BeamLength: 0.001,
		}
		result := CalculatePlankCapacity(cfg, woodProp)
		if result.AllowLoad <= 0 {
			t.Errorf("极小梁长时 AllowLoad 应为正数，得到 %f", result.AllowLoad)
		}
		if math.IsInf(result.AllowLoad, 0) || math.IsNaN(result.AllowLoad) {
			t.Errorf("AllowLoad 不应为无穷大或NaN，得到 %f", result.AllowLoad)
		}
	})

	t.Run("依崖式小角度测试", func(t *testing.T) {
		cfg := PlankTypeConfig{
			Type:       models.PlankTypeCliffHugging,
			BeamLength: 2.0,
			CliffAngle: 0,
		}
		result := CalculatePlankCapacity(cfg, woodProp)
		if result.AllowLoad < 0 {
			t.Errorf("CliffAngle=0 时 AllowLoad 不应为负，得到 %f", result.AllowLoad)
		}
	})
}

func TestCompareAllForms(t *testing.T) {
	site := createTestSite()
	woodProp := createWoodProps()
	beamCount := 15

	items := CompareAllForms(site, woodProp, beamCount)

	if len(items) != 3 {
		t.Fatalf("期望返回3种栈道形式对比，得到 %d 种", len(items))
	}

	expectedTypes := []string{models.PlankTypeStandard, models.PlankTypeNoPillar, models.PlankTypeCliffHugging}
	for i, expectedType := range expectedTypes {
		if items[i].PlankType != expectedType {
			t.Errorf("第%d项类型错误，期望 %s，得到 %s", i, expectedType, items[i].PlankType)
		}
	}

	stdItem := items[0]
	if stdItem.LoadCapacityIdx != 100.0 {
		t.Errorf("标准式承载力指数应为100，得到 %f", stdItem.LoadCapacityIdx)
	}
	if stdItem.MaterialIdx != 100.0 {
		t.Errorf("标准式材料用量指数应为100，得到 %f", stdItem.MaterialIdx)
	}

	for i, item := range items {
		if item.Capacity.MaxMoment <= 0 {
			t.Errorf("第%d项 MaxMoment 应为正数，得到 %f", i, item.Capacity.MaxMoment)
		}
		if item.Capacity.AllowLoad <= 0 {
			t.Errorf("第%d项 AllowLoad 应为正数，得到 %f", i, item.Capacity.AllowLoad)
		}
		if item.MaterialUsage.TotalWoodVolume <= 0 {
			t.Errorf("第%d项 TotalWoodVolume 应为正数，得到 %f", i, item.MaterialUsage.TotalWoodVolume)
		}
		if item.LoadCapacityIdx <= 0 {
			t.Errorf("第%d项 LoadCapacityIdx 应为正数，得到 %f", i, item.LoadCapacityIdx)
		}
		if item.MaterialIdx <= 0 {
			t.Errorf("第%d项 MaterialIdx 应为正数，得到 %f", i, item.MaterialIdx)
		}
		if item.SafetyIdx < 50 || item.SafetyIdx > 100 {
			t.Errorf("第%d项 SafetyIdx 应在 [50, 100] 范围内，得到 %f", i, item.SafetyIdx)
		}
		if item.OverallScore <= 0 {
			t.Errorf("第%d项 OverallScore 应为正数，得到 %f", i, item.OverallScore)
		}

		if len(item.Pros) == 0 {
			t.Errorf("第%d项 Pros 不应为空", i)
		}
		if item.Description == "" {
			t.Errorf("第%d项 Description 不应为空", i)
		}
		if item.LiteratureRef == "" {
			t.Errorf("第%d项 LiteratureRef 不应为空", i)
		}
	}

	noPillarItem := items[1]
	if noPillarItem.LoadCapacityIdx >= 100 {
		t.Errorf("无柱式承载力指数应小于标准式，得到 %f", noPillarItem.LoadCapacityIdx)
	}
}

func TestGetStandardConfig(t *testing.T) {
	cfg := GetPlankTypeConfig(models.PlankTypeStandard)

	if cfg.Type != models.PlankTypeStandard {
		t.Errorf("Type 错误，期望 %s，得到 %s", models.PlankTypeStandard, cfg.Type)
	}
	if !cfg.HasPillar {
		t.Error("标准式 HasPillar 应为 true")
	}
	if cfg.BeamLength != 2.5 {
		t.Errorf("BeamLength 错误，期望 2.5，得到 %f", cfg.BeamLength)
	}
	if cfg.InsertDepth != 0.8 {
		t.Errorf("InsertDepth 错误，期望 0.8，得到 %f", cfg.InsertDepth)
	}
	if cfg.CliffAngle != 90.0 {
		t.Errorf("CliffAngle 错误，期望 90.0，得到 %f", cfg.CliffAngle)
	}
	if cfg.PillarHeight != 3.0 {
		t.Errorf("PillarHeight 错误，期望 3.0，得到 %f", cfg.PillarHeight)
	}
	if cfg.PillarCount != 1 {
		t.Errorf("PillarCount 错误，期望 1，得到 %d", cfg.PillarCount)
	}
	if cfg.Description == "" {
		t.Error("Description 不应为空")
	}
	if cfg.LiteratureRef == "" {
		t.Error("LiteratureRef 不应为空")
	}
}

func TestGetNoPillarConfig(t *testing.T) {
	cfg := GetPlankTypeConfig(models.PlankTypeNoPillar)

	if cfg.Type != models.PlankTypeNoPillar {
		t.Errorf("Type 错误，期望 %s，得到 %s", models.PlankTypeNoPillar, cfg.Type)
	}
	if cfg.HasPillar {
		t.Error("无柱式 HasPillar 应为 false")
	}
	if cfg.BeamLength != 2.0 {
		t.Errorf("BeamLength 错误，期望 2.0，得到 %f", cfg.BeamLength)
	}
	if cfg.InsertDepth != 1.2 {
		t.Errorf("InsertDepth 错误，期望 1.2，得到 %f", cfg.InsertDepth)
	}
	if cfg.CliffAngle != 90.0 {
		t.Errorf("CliffAngle 错误，期望 90.0，得到 %f", cfg.CliffAngle)
	}
	if cfg.PillarHeight != 0 {
		t.Errorf("PillarHeight 错误，期望 0，得到 %f", cfg.PillarHeight)
	}
	if cfg.PillarCount != 0 {
		t.Errorf("PillarCount 错误，期望 0，得到 %d", cfg.PillarCount)
	}
	if cfg.Description == "" {
		t.Error("Description 不应为空")
	}
	if cfg.LiteratureRef == "" {
		t.Error("LiteratureRef 不应为空")
	}
}

func TestGetCliffHuggingConfig(t *testing.T) {
	cfg := GetPlankTypeConfig(models.PlankTypeCliffHugging)

	if cfg.Type != models.PlankTypeCliffHugging {
		t.Errorf("Type 错误，期望 %s，得到 %s", models.PlankTypeCliffHugging, cfg.Type)
	}
	if cfg.HasPillar {
		t.Error("依崖式 HasPillar 应为 false")
	}
	if cfg.BeamLength != 1.5 {
		t.Errorf("BeamLength 错误，期望 1.5，得到 %f", cfg.BeamLength)
	}
	if cfg.InsertDepth != 0.3 {
		t.Errorf("InsertDepth 错误，期望 0.3，得到 %f", cfg.InsertDepth)
	}
	if cfg.CliffAngle != 60.0 {
		t.Errorf("CliffAngle 错误，期望 60.0，得到 %f", cfg.CliffAngle)
	}
	if cfg.PillarHeight != 0 {
		t.Errorf("PillarHeight 错误，期望 0，得到 %f", cfg.PillarHeight)
	}
	if cfg.PillarCount != 0 {
		t.Errorf("PillarCount 错误，期望 0，得到 %d", cfg.PillarCount)
	}
	if cfg.Description == "" {
		t.Error("Description 不应为空")
	}
	if cfg.LiteratureRef == "" {
		t.Error("LiteratureRef 不应为空")
	}
}

func TestGetPlankTypeConfigInvalid(t *testing.T) {
	cfg := GetPlankTypeConfig("invalid_type")

	if cfg.Type != models.PlankTypeStandard {
		t.Errorf("无效类型应返回标准式配置，得到 %s", cfg.Type)
	}
}

func TestBuildPlankTypeConfig(t *testing.T) {
	t.Run("使用自定义参数构建配置", func(t *testing.T) {
		site := &models.PlankroadSite{
			BeamInsertDepth: 1.0,
			CliffAngle:      75.0,
			HasPillar:       false,
		}

		cfg := BuildPlankTypeConfig(site, models.PlankTypeStandard)

		if cfg.InsertDepth != 1.0 {
			t.Errorf("InsertDepth 应使用 site 值，期望 1.0，得到 %f", cfg.InsertDepth)
		}
		if cfg.CliffAngle != 75.0 {
			t.Errorf("CliffAngle 应使用 site 值，期望 75.0，得到 %f", cfg.CliffAngle)
		}
		if cfg.HasPillar {
			t.Error("HasPillar 应为 false")
		}
		if cfg.PillarCount != 0 {
			t.Errorf("PillarCount 应为 0，得到 %d", cfg.PillarCount)
		}
		if cfg.PillarHeight != 0 {
			t.Errorf("PillarHeight 应为 0，得到 %f", cfg.PillarHeight)
		}
	})

	t.Run("使用默认参数构建配置", func(t *testing.T) {
		site := &models.PlankroadSite{
			BeamInsertDepth: 0,
			CliffAngle:      0,
			HasPillar:       true,
		}

		cfg := BuildPlankTypeConfig(site, models.PlankTypeStandard)

		if cfg.InsertDepth != 0.8 {
			t.Errorf("InsertDepth 应使用默认值，期望 0.8，得到 %f", cfg.InsertDepth)
		}
		if cfg.CliffAngle != 90.0 {
			t.Errorf("CliffAngle 应使用默认值，期望 90.0，得到 %f", cfg.CliffAngle)
		}
		if !cfg.HasPillar {
			t.Error("HasPillar 应为 true")
		}
	})
}

func TestCalculateMaterialUsage(t *testing.T) {
	beamCount := 15

	testCases := []struct {
		name              string
		cfg               PlankTypeConfig
		expectPillarVol   bool
		minTotalVolume    float64
		maxTotalVolume    float64
	}{
		{
			name:            "标准式（有立柱）",
			cfg:             GetPlankTypeConfig(models.PlankTypeStandard),
			expectPillarVol: true,
			minTotalVolume:  2.0,
			maxTotalVolume:  5.0,
		},
		{
			name:            "无柱式",
			cfg:             GetPlankTypeConfig(models.PlankTypeNoPillar),
			expectPillarVol: false,
			minTotalVolume:  2.0,
			maxTotalVolume:  3.0,
		},
		{
			name:            "依崖式",
			cfg:             GetPlankTypeConfig(models.PlankTypeCliffHugging),
			expectPillarVol: false,
			minTotalVolume:  1.0,
			maxTotalVolume:  2.0,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := CalculateMaterialUsage(tc.cfg, beamCount)

			if result.BeamWoodVolume <= 0 {
				t.Errorf("BeamWoodVolume 应为正数，得到 %f", result.BeamWoodVolume)
			}

			if tc.expectPillarVol {
				if result.PillarWoodVolume <= 0 {
					t.Errorf("PillarWoodVolume 应为正数，得到 %f", result.PillarWoodVolume)
				}
			} else {
				if result.PillarWoodVolume != 0 {
					t.Errorf("PillarWoodVolume 应为 0，得到 %f", result.PillarWoodVolume)
				}
			}

			expectedBeamVol := tc.cfg.BeamLength * 0.25 * 0.30 * float64(beamCount)
			if math.Abs(result.BeamWoodVolume-expectedBeamVol) > 1e-6 {
				t.Errorf("BeamWoodVolume 计算错误，期望 %f，得到 %f", expectedBeamVol, result.BeamWoodVolume)
			}

			expectedPillarVol := 0.0
			if tc.cfg.HasPillar && tc.cfg.PillarCount > 0 {
				expectedPillarVol = 0.2 * 0.2 * tc.cfg.PillarHeight * float64(tc.cfg.PillarCount) * float64(beamCount)
			}
			if math.Abs(result.PillarWoodVolume-expectedPillarVol) > 1e-6 {
				t.Errorf("PillarWoodVolume 计算错误，期望 %f，得到 %f", expectedPillarVol, result.PillarWoodVolume)
			}

			expectedTotal := expectedBeamVol + expectedPillarVol
			if math.Abs(result.TotalWoodVolume-expectedTotal) > 1e-6 {
				t.Errorf("TotalWoodVolume 计算错误，期望 %f，得到 %f", expectedTotal, result.TotalWoodVolume)
			}

			if result.TotalWoodVolume < tc.minTotalVolume || result.TotalWoodVolume > tc.maxTotalVolume {
				t.Errorf("TotalWoodVolume 超出合理范围 [%.2f, %.2f]，得到 %f", tc.minTotalVolume, tc.maxTotalVolume, result.TotalWoodVolume)
			}
		})
	}

	t.Run("无立柱配置", func(t *testing.T) {
		cfg := PlankTypeConfig{
			BeamLength: 2.0,
			HasPillar:  false,
		}
		result := CalculateMaterialUsage(cfg, 10)
		if result.PillarWoodVolume != 0 {
			t.Errorf("HasPillar=false 时 PillarWoodVolume 应为 0，得到 %f", result.PillarWoodVolume)
		}
	})

	t.Run("立柱数量为0", func(t *testing.T) {
		cfg := PlankTypeConfig{
			BeamLength:   2.0,
			HasPillar:    true,
			PillarCount:  0,
			PillarHeight: 3.0,
		}
		result := CalculateMaterialUsage(cfg, 10)
		if result.PillarWoodVolume != 0 {
			t.Errorf("PillarCount=0 时 PillarWoodVolume 应为 0，得到 %f", result.PillarWoodVolume)
		}
	})
}

func TestGetPlankTypeProsCons(t *testing.T) {
	testCases := []struct {
		plankType     string
		minProsCount  int
		minConsCount  int
	}{
		{
			plankType:    models.PlankTypeStandard,
			minProsCount: 3,
			minConsCount: 2,
		},
		{
			plankType:    models.PlankTypeNoPillar,
			minProsCount: 2,
			minConsCount: 3,
		},
		{
			plankType:    models.PlankTypeCliffHugging,
			minProsCount: 2,
			minConsCount: 3,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.plankType, func(t *testing.T) {
			pros, cons := GetPlankTypeProsCons(tc.plankType)

			if len(pros) < tc.minProsCount {
				t.Errorf("Pros 数量不足，期望至少 %d 条，得到 %d 条", tc.minProsCount, len(pros))
			}
			if len(cons) < tc.minConsCount {
				t.Errorf("Cons 数量不足，期望至少 %d 条，得到 %d 条", tc.minConsCount, len(cons))
			}

			for i, pro := range pros {
				if pro == "" {
					t.Errorf("Pros 第 %d 条不应为空", i)
				}
			}
			for i, con := range cons {
				if con == "" {
					t.Errorf("Cons 第 %d 条不应为空", i)
				}
			}
		})
	}

	t.Run("未知类型", func(t *testing.T) {
		pros, _ := GetPlankTypeProsCons("unknown")
		if len(pros) == 0 {
			t.Error("未知类型 Pros 不应为空")
		}
	})
}

func TestComparisonItemScoring(t *testing.T) {
	site := createTestSite()
	woodProp := createWoodProps()
	beamCount := 15

	items := CompareAllForms(site, woodProp, beamCount)

	if len(items) != 3 {
		t.Fatalf("期望3个对比项，得到 %d", len(items))
	}

	t.Run("标准式评分基准", func(t *testing.T) {
		std := items[0]

		if math.Abs(std.LoadCapacityIdx-100.0) > 1e-6 {
			t.Errorf("标准式 LoadCapacityIdx 应为 100，得到 %f", std.LoadCapacityIdx)
		}
		if math.Abs(std.MaterialIdx-100.0) > 1e-6 {
			t.Errorf("标准式 MaterialIdx 应为 100，得到 %f", std.MaterialIdx)
		}

		expectedScore := std.LoadCapacityIdx*0.4 + (200-std.MaterialIdx)*0.3 + std.SafetyIdx*0.3
		if math.Abs(std.OverallScore-expectedScore) > 1e-6 {
			t.Errorf("标准式 OverallScore 计算错误，期望 %f，得到 %f", expectedScore, std.OverallScore)
		}

		if std.OverallScore < 70 || std.OverallScore > 130 {
			t.Errorf("标准式 OverallScore 超出合理范围 [70, 130]，得到 %f", std.OverallScore)
		}
	})

	t.Run("无柱式评分", func(t *testing.T) {
		noPillar := items[1]

		if noPillar.LoadCapacityIdx >= 100 {
			t.Errorf("无柱式 LoadCapacityIdx 应小于100，得到 %f", noPillar.LoadCapacityIdx)
		}
		if noPillar.MaterialIdx >= 100 {
			t.Errorf("无柱式 MaterialIdx 应小于100（材料用量少），得到 %f", noPillar.MaterialIdx)
		}
		if noPillar.SafetyIdx < 50 || noPillar.SafetyIdx > 100 {
			t.Errorf("无柱式 SafetyIdx 应在 [50, 100] 范围内，得到 %f", noPillar.SafetyIdx)
		}

		expectedScore := noPillar.LoadCapacityIdx*0.4 + (200-noPillar.MaterialIdx)*0.3 + noPillar.SafetyIdx*0.3
		if math.Abs(noPillar.OverallScore-expectedScore) > 1e-6 {
			t.Errorf("无柱式 OverallScore 计算错误，期望 %f，得到 %f", expectedScore, noPillar.OverallScore)
		}
	})

	t.Run("依崖式评分", func(t *testing.T) {
		cliff := items[2]

		if cliff.LoadCapacityIdx <= 0 {
			t.Errorf("依崖式 LoadCapacityIdx 应为正数，得到 %f", cliff.LoadCapacityIdx)
		}
		if cliff.MaterialIdx <= 0 {
			t.Errorf("依崖式 MaterialIdx 应为正数，得到 %f", cliff.MaterialIdx)
		}
		if cliff.SafetyIdx < 50 || cliff.SafetyIdx > 100 {
			t.Errorf("依崖式 SafetyIdx 应在 [50, 100] 范围内，得到 %f", cliff.SafetyIdx)
		}

		expectedScore := cliff.LoadCapacityIdx*0.4 + (200-cliff.MaterialIdx)*0.3 + cliff.SafetyIdx*0.3
		if math.Abs(cliff.OverallScore-expectedScore) > 1e-6 {
			t.Errorf("依崖式 OverallScore 计算错误，期望 %f，得到 %f", expectedScore, cliff.OverallScore)
		}
	})

	t.Run("安全指数范围验证", func(t *testing.T) {
		for i, item := range items {
			if item.SafetyIdx < 50 {
				t.Errorf("第%d项 SafetyIdx 不应小于50，得到 %f", i, item.SafetyIdx)
			}
			if item.SafetyIdx > 100 {
				t.Errorf("第%d项 SafetyIdx 不应大于100，得到 %f", i, item.SafetyIdx)
			}
		}
	})

	t.Run("材料指数权重验证", func(t *testing.T) {
		std := items[0]
		noPillar := items[1]

		loadContrib := (noPillar.LoadCapacityIdx - std.LoadCapacityIdx) * 0.4
		materialContrib := ((200 - noPillar.MaterialIdx) - (200 - std.MaterialIdx)) * 0.3
		safetyContrib := (noPillar.SafetyIdx - std.SafetyIdx) * 0.3
		scoreDiff := noPillar.OverallScore - std.OverallScore

		expectedDiff := loadContrib + materialContrib + safetyContrib
		if math.Abs(scoreDiff-expectedDiff) > 1e-6 {
			t.Errorf("评分差值计算错误，期望 %f，得到 %f", expectedDiff, scoreDiff)
		}
	})
}
