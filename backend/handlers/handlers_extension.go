package handlers

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"plankroad-backend/models"
	"plankroad-backend/modules/bus"
	"plankroad-backend/modules/structural_simulator"
	"plankroad-backend/modules/weathering_evaluator"
	"plankroad-backend/pkg/era_comparator"
	"plankroad-backend/pkg/form_comparator"
	"plankroad-backend/pkg/retrofit_simulator"
	"plankroad-backend/pkg/vr_plank_road"
	"plankroad-backend/simulation"
)

// ============================================
// 扩展API处理器：栈道形式对比、跨时代对比、碳纤维加固、虚拟漫游
// 新增独立文件，不修改原有handlers.go
// ============================================

type ExtensionHandler struct {
	*Handler
	structuralSim  *structural_simulator.StructuralSimulator
	weatheringEval *weathering_evaluator.WeatheringEvaluator
}

func NewExtensionHandler(base *Handler, sim *structural_simulator.StructuralSimulator, we *weathering_evaluator.WeatheringEvaluator) *ExtensionHandler {
	return &ExtensionHandler{
		Handler:        base,
		structuralSim:  sim,
		weatheringEval: we,
	}
}

// ============================================
// 栈道形式对比 API
// ============================================

// ComparePlankTypes 对比三种栈道形式的结构性能
// POST /api/sites/:id/compare-plank-types
func (h *ExtensionHandler) ComparePlankTypes(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid site id"})
		return
	}

	ctx := c.Request.Context()
	site, err := h.dtuReceiver.GetSiteRepo().GetByID(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 获取最近24小时读数
	endTime := time.Now()
	startTime := endTime.Add(-24 * time.Hour)
	readings, err := h.dtuReceiver.GetSensorRepo().GetBySite(ctx, id, startTime, endTime, 1000)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 异步执行对比（因为要做3次FEM仿真）
	go func() {
		comparison := simulation.CompareAllPlankTypes(site, readings)
		evt := bus.Event{
			Type:      "plank_type_comparison_ready",
			Timestamp: time.Now(),
			SiteID:    id,
			Payload:   comparison,
		}
		_ = h.bus.Publish(context.Background(), evt)
	}()

	// 先获取标准式的结果作为快速响应
	baseSim, err := h.structuralSim.RunForSite(id, "api")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"message":      "栈道形式对比计算中，标准式结果已返回",
		"site_id":      id,
		"base_simulation": baseSim,
		"plank_types": []string{
			models.PlankTypeStandard,
			models.PlankTypeNoPillar,
			models.PlankTypeCliffHugging,
		},
	})
}

// GetPlankTypeComparison 同步获取栈道形式对比结果（会阻塞等待计算）
// POST /api/sites/:id/compare-plank-types/sync
func (h *ExtensionHandler) GetPlankTypeComparisonSync(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid site id"})
		return
	}

	ctx := c.Request.Context()
	site, err := h.dtuReceiver.GetSiteRepo().GetByID(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	endTime := time.Now()
	startTime := endTime.Add(-24 * time.Hour)
	readings, err := h.dtuReceiver.GetSensorRepo().GetBySite(ctx, id, startTime, endTime, 1000)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	comparison := simulation.CompareAllPlankTypes(site, readings)
	c.JSON(http.StatusOK, comparison)
}

// ============================================
// 跨时代对比 API
// ============================================

// CompareEra 古代栈道 vs 现代桥梁对比
// POST /api/sites/:id/compare-era
func (h *ExtensionHandler) CompareEra(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid site id"})
		return
	}

	var req struct {
		ModernBridgeType string `json:"modern_bridge_type"` // suspension, cable_stayed, box_girder
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		req.ModernBridgeType = "suspension" // 默认对比悬索桥
	}

	ctx := c.Request.Context()
	site, err := h.dtuReceiver.GetSiteRepo().GetByID(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 获取最新仿真结果
	sim, err := h.structuralSim.RunForSite(id, "api")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	comparison := era_comparator.CompareEra(site, sim, req.ModernBridgeType)
	c.JSON(http.StatusOK, comparison)
}

// GetAvailableModernBridges 获取可用的现代桥梁类型列表
// GET /api/modern-bridges
func (h *ExtensionHandler) GetAvailableModernBridges(c *gin.Context) {
	bridges := []gin.H{
		{
			"type":           "suspension",
			"name":           "现代悬索桥",
			"max_span_m":     1991,
			"material":       "高强度钢",
			"strength_mpa":   1860,
			"typical_year":   1998,
			"description":    "主缆承重，适用于超大跨度",
			"example":        "日本明石海峡大桥(1991m)",
		},
		{
			"type":           "cable_stayed",
			"name":           "斜拉桥",
			"max_span_m":     1104,
			"material":       "钢箱梁+钢索",
			"strength_mpa":   1770,
			"typical_year":   2012,
			"description":    "斜拉索直接承重，跨越能力强",
			"example":        "俄罗斯岛大桥(1104m)",
		},
		{
			"type":           "box_girder",
			"name":           "预应力混凝土箱梁桥",
			"max_span_m":     300,
			"material":       "C50混凝土+预应力钢束",
			"strength_mpa":   50,
			"typical_year":   2000,
			"description":    "预应力混凝土结构，经济性好",
			"example":        "重庆石板坡长江大桥(330m)",
		},
	}

	c.JSON(http.StatusOK, gin.H{
		"modern_bridges": bridges,
		"ancient_bridges": []gin.H{
			{"type": "plank_road", "name": "古栈道", "max_span_m": 3.0, "year": -300},
			{"type": "stone_arch", "name": "石拱桥", "max_span_m": 37, "year": 605},
			{"type": "chain_bridge", "name": "铁索桥", "max_span_m": 100, "year": 1706},
		},
	})
}

// ============================================
// 碳纤维加固效果仿真 API
// ============================================

// SimulateCFRPReinforcement 模拟碳纤维加固效果
// POST /api/sites/:id/simulate-cfrp
func (h *ExtensionHandler) SimulateCFRPReinforcement(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid site id"})
		return
	}

	// 解析CFRP配置，使用默认值填充缺失字段
	var cfg models.CFRPConfig
	if err := c.ShouldBindJSON(&cfg); err != nil {
		// 使用默认配置
		defaultCfg := retrofit_simulator.NewDefaultCFRPConfig()
		cfg = *defaultCfg
	}

	// 校验并填充默认值
	if cfg.LayerCount == 0 {
		cfg.LayerCount = 2
	}
	if cfg.LayerThickness == 0 {
		cfg.LayerThickness = 0.167
	}
	if cfg.Width == 0 {
		cfg.Width = 200
	}
	if cfg.ElasticModulus == 0 {
		cfg.ElasticModulus = 230
	}
	if cfg.TensileStrength == 0 {
		cfg.TensileStrength = 3500
	}
	if cfg.ReinforceMode == "" {
		cfg.ReinforceMode = "bottom"
	}

	ctx := c.Request.Context()
	site, err := h.dtuReceiver.GetSiteRepo().GetByID(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 获取最新仿真结果
	originalSim, err := h.structuralSim.RunForSite(id, "api")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 模拟加固效果
	result := retrofit_simulator.SimulateCFRPReinforcement(originalSim, &cfg, site)
	c.JSON(http.StatusOK, result)
}

// GetCFRPConfigOptions 获取CFRP加固配置选项
// GET /api/cfrp-options
func (h *ExtensionHandler) GetCFRPConfigOptions(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"material": gin.H{
			"name":               "高强度碳纤维布(CFRP)",
			"elastic_modulus_gpa": 230,
			"tensile_strength_mpa": 3500,
			"ultimate_strain":    0.015,
			"density_g_cm3":      1.8,
			"cost_per_sqm_yuan":  1200,
		},
		"reinforce_modes": []gin.H{
			{"mode": "bottom", "name": "底贴式", "description": "粘贴于梁底受拉区，主要提高抗弯承载力"},
			{"mode": "side", "name": "侧贴式", "description": "粘贴于梁两侧，主要提高抗剪承载力"},
			{"mode": "u_shaped", "name": "U型包裹", "description": "U型包裹，同时提高抗弯和抗剪"},
		},
		"typical_configs": []gin.H{
			{"name": "轻度加固", "layers": 1, "thickness_mm": 0.167, "width_mm": 150, "approx_cost_per_beam_yuan": 500},
			{"name": "中度加固", "layers": 2, "thickness_mm": 0.167, "width_mm": 200, "approx_cost_per_beam_yuan": 1200},
			{"name": "重度加固", "layers": 3, "thickness_mm": 0.167, "width_mm": 300, "approx_cost_per_beam_yuan": 2500},
		},
	})
}

// ============================================
// 虚拟漫游 API
// ============================================

// GenerateVirtualWalkPath 生成虚拟漫游路径
// GET /api/sites/:id/virtual-walk
func (h *ExtensionHandler) GenerateVirtualWalkPath(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid site id"})
		return
	}

	ctx := c.Request.Context()
	site, err := h.dtuReceiver.GetSiteRepo().GetByID(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 可选参数：栈道类型
	plankType := c.DefaultQuery("plank_type", "")
	if plankType != "" {
		site.PlankType = plankType
	}

	path := vr_plank_road.GenerateVirtualWalkPath(site)
	effects := vr_plank_road.GetFirstPersonEffects(getSitePlankType(site))
	adventureLevel := vr_plank_road.GetAdventureLevel(site)

	c.JSON(http.StatusOK, gin.H{
		"path":            path,
		"effects":         effects,
		"adventure_level": adventureLevel,
		"max_adventure_level": 10,
	})
}

// GetAdventureInfo 获取栈道惊险程度信息
// GET /api/sites/:id/adventure-info
func (h *ExtensionHandler) GetAdventureInfo(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid site id"})
		return
	}

	ctx := c.Request.Context()
	site, err := h.dtuReceiver.GetSiteRepo().GetByID(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	adventureLevel := vr_plank_road.GetAdventureLevel(site)
	plankType := getSitePlankType(site)
	plankCfg := form_comparator.BuildPlankTypeConfig(site, plankType)
	effects := vr_plank_road.GetFirstPersonEffects(plankType)

	c.JSON(http.StatusOK, gin.H{
		"site_id":          id,
		"site_name":        site.SiteName,
		"plank_type":       plankType,
		"plank_type_desc":  form_comparator.GetPlankTypeConfig(plankType).Description,
		"adventure_level":  adventureLevel,
		"max_level":        10,
		"height_m":         site.Elevation,
		"total_length_m":   site.TotalLength,
		"beam_count":       site.BeamCount,
		"has_pillar":       site.HasPillar,
		"pillar_height_m":  plankCfg.PillarHeight,
		"first_person_effects": effects,
		"historical_period": site.ConstructionEra,
		"age_years":        2300,
	})
}

// 辅助函数：获取栈道类型
func getSitePlankType(site *models.PlankroadSite) string {
	if site.PlankType != "" {
		return site.PlankType
	}
	return models.PlankTypeStandard
}

// GetPlankTypePresets 获取栈道形式预设配置
// GET /api/plank-type-presets
func (h *ExtensionHandler) GetPlankTypePresets(c *gin.Context) {
	presets := make([]gin.H, 0)
	for _, pt := range []string{
		models.PlankTypeStandard,
		models.PlankTypeNoPillar,
		models.PlankTypeCliffHugging,
	} {
		cfg := form_comparator.GetPlankTypeConfig(pt)
		pros, cons := form_comparator.GetPlankTypeProsCons(pt)
		presets = append(presets, gin.H{
			"type":              pt,
			"description":       cfg.Description,
			"has_pillar":        cfg.HasPillar,
			"beam_length_m":     cfg.BeamLength,
			"insert_depth_m":    cfg.InsertDepth,
			"cliff_angle_deg":   cfg.CliffAngle,
			"pillar_height_m":   cfg.PillarHeight,
			"pillar_count":      cfg.PillarCount,
			"advantages":        pros,
			"disadvantages":     cons,
		})
	}
	c.JSON(http.StatusOK, gin.H{"plank_type_presets": presets})
}
