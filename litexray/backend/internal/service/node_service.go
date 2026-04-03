package service

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"time"

	"github.com/litexray/panel/internal/model"

	"gorm.io/gorm"
)

type NodeService struct {
	db *gorm.DB
}

func NewNodeService(db *gorm.DB) *NodeService {
	return &NodeService{db: db}
}

func (s *NodeService) Create(node *model.Node) error {
	if node.Token == "" {
		node.Token = generateToken()
	}
	return s.db.Create(node).Error
}

func (s *NodeService) GetByID(id uint) (*model.Node, error) {
	var node model.Node
	err := s.db.First(&node, id).Error
	if err != nil {
		return nil, err
	}
	return &node, nil
}

func (s *NodeService) GetByToken(token string) (*model.Node, error) {
	var node model.Node
	err := s.db.Where("token = ?", token).First(&node).Error
	if err != nil {
		return nil, err
	}
	return &node, nil
}

func (s *NodeService) List() ([]model.Node, error) {
	var nodes []model.Node
	err := s.db.Order("created_at DESC").Find(&nodes).Error
	return nodes, err
}

func (s *NodeService) Update(node *model.Node) error {
	return s.db.Save(node).Error
}

func (s *NodeService) Delete(id uint) error {
	return s.db.Delete(&model.Node{}, id).Error
}

func (s *NodeService) UpdateStatus(id uint, status string) error {
	now := time.Now()
	return s.db.Model(&model.Node{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":     status,
		"last_seen_at": now,
	}).Error
}

func (s *NodeService) MarkOfflineIfNoHeartbeat(timeout time.Duration) error {
	cutoff := time.Now().Add(-timeout)
	return s.db.Model(&model.Node{}).
		Where("status = 'online' AND (last_seen_at IS NULL OR last_seen_at < ?)", cutoff).
		Update("status", "offline").Error
}

func (s *NodeService) GenerateConfig(node *model.Node) (string, error) {
	// Get all active inbounds for this node
	var inbounds []model.Inbound
	if err := s.db.Where("node_id = ? AND is_active = ?", node.ID, true).Find(&inbounds).Error; err != nil {
		return "", err
	}

	// Get all active users
	var users []model.User
	if err := s.db.Where("status = 'active'").Find(&users).Error; err != nil {
		return "", err
	}

	// Build Xray config
	config := buildXrayConfig(node, inbounds, users)
	
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return "", err
	}

	return string(data), nil
}

func buildXrayConfig(node *model.Node, inbounds []model.Inbound, users []model.User) map[string]interface{} {
	inboundConfigs := make([]map[string]interface{}, 0, len(inbounds))

	for _, inbound := range inbounds {
		inboundConfig := buildInboundConfig(inbound, users)
		inboundConfigs = append(inboundConfigs, inboundConfig)
	}

	return map[string]interface{}{
		"log": map[string]interface{}{
			"loglevel": "warning",
		},
		"inbounds": inboundConfigs,
		"outbounds": []map[string]interface{}{
			{
				"protocol": "freedom",
				"tag":      "direct",
			},
			{
				"protocol": "blackhole",
				"tag":      "blocked",
			},
		},
		"routing": map[string]interface{}{
			"domainStrategy": "AsIs",
			"rules": []map[string]interface{}{
				{
					"type":        "field",
					"ip":          []string{"geoip:private"},
					"outboundTag": "blocked",
				},
			},
		},
	}
}

func buildInboundConfig(inbound model.Inbound, users []model.User) map[string]interface{} {
	// Parse existing settings or create new ones
	var settings map[string]interface{}
	json.Unmarshal([]byte(inbound.Settings), &settings)

	if settings == nil {
		settings = make(map[string]interface{})
	}

	// Add clients based on protocol
	clients := make([]map[string]interface{}, 0, len(users))
	
	for _, user := range users {
		client := map[string]interface{}{
			"id":       user.UUID,
			"email":    user.Username,
			"limitIp":  2,
			"totalGB":  user.TrafficLimitBytes,
			"expiryTime": user.ExpireAt * 1000, // Xray expects milliseconds
			"enable":   true,
			"tgId":     "",
			"subId":    user.UUID[:8],
		}
		clients = append(clients, client)
	}

	settings["clients"] = clients

	// Parse stream settings
	var streamSettings map[string]interface{}
	if inbound.StreamSettings != "" {
		json.Unmarshal([]byte(inbound.StreamSettings), &streamSettings)
	}

	return map[string]interface{}{
		"tag":            inbound.Tag,
		"listen":         "0.0.0.0",
		"port":           inbound.Port,
		"protocol":       inbound.Protocol,
		"settings":       settings,
		"streamSettings": streamSettings,
		"sniffing": map[string]interface{}{
			"enabled":     true,
			"destOverride": []string{"http", "tls"},
		},
	}
}

func (s *NodeService) GetStats() (NodeStats, error) {
	var stats NodeStats

	s.db.Model(&model.Node{}).Count(&stats.TotalNodes)
	s.db.Model(&model.Node{}).Where("status = 'online'").Count(&stats.OnlineNodes)
	s.db.Model(&model.Node{}).Where("status = 'offline'").Count(&stats.OfflineNodes)

	return stats, nil
}

type NodeStats struct {
	TotalNodes   int64 `json:"total_nodes"`
	OnlineNodes  int64 `json:"online_nodes"`
	OfflineNodes int64 `json:"offline_nodes"`
}

func generateToken() string {
	bytes := make([]byte, 32)
	rand.Read(bytes)
	return fmt.Sprintf("%x", bytes)
}
