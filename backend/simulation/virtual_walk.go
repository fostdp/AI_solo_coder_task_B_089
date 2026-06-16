package simulation

import (
	"plankroad-backend/models"
	"plankroad-backend/pkg/vr_plank_road"
)

// ============================================
// 虚拟漫游：已重构为独立模块 pkg/vr_plank_road
// 本文件作为兼容层，转发调用到新模块
// ============================================

// WalkPathConfig 兼容别名
type WalkPathConfig = vr_plank_road.WalkPathConfig

// DefaultWalkConfig 兼容别名
var DefaultWalkConfig = vr_plank_road.DefaultWalkConfig

// GenerateVirtualWalkPath 转发调用
func GenerateVirtualWalkPath(site *models.PlankroadSite, customConfig ...WalkPathConfig) *models.VirtualWalkPath {
	var vrConfig []vr_plank_road.WalkPathConfig
	for _, cfg := range customConfig {
		vrConfig = append(vrConfig, vr_plank_road.WalkPathConfig(cfg))
	}
	return vr_plank_road.GenerateVirtualWalkPath(site, vrConfig...)
}

// GetFirstPersonEffects 转发调用
func GetFirstPersonEffects(plankType string) map[string]interface{} {
	return vr_plank_road.GetFirstPersonEffects(plankType)
}

// GetAdventureLevel 转发调用
func GetAdventureLevel(site *models.PlankroadSite) int {
	return vr_plank_road.GetAdventureLevel(site)
}

// GetStoryPoints 转发调用
func GetStoryPoints(siteID int) []models.StoryPoint {
	return vr_plank_road.GetStoryPoints(siteID)
}

// GetDefaultWalkConfig 转发调用
func GetDefaultWalkConfig() WalkPathConfig {
	return vr_plank_road.GetDefaultWalkConfig()
}
