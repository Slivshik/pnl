package service

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/litexray/internal/model"
)

// SubscriptionService handles subscription generation in multiple formats
type SubscriptionService struct {
	db *database.Database
}

func NewSubscriptionService(db *database.Database) *SubscriptionService {
	return &SubscriptionService{db: db}
}

// GetSubscription returns subscription data in requested format
func (s *SubscriptionService) GetSubscription(uuid, format, userAgent string) ([]byte, string, error) {
	// Get user and their inbounds
	user, inbounds, err := s.getUserInbounds(uuid)
	if err != nil {
		return nil, "", err
	}

	// Determine format from User-Agent or explicit parameter
	if format == "" {
		format = detectFormatFromUA(userAgent)
	}

	switch strings.ToLower(format) {
	case "clash", "mihomo":
		return s.generateClashConfig(user, inbounds)
	case "singbox", "sing-box":
		return s.generateSingBoxConfig(user, inbounds)
	case "base64":
		return s.generateBase64Config(user, inbounds)
	case "raw", "json":
		return s.generateRawJSONConfig(user, inbounds)
	default:
		// Default to base64 encoded links
		return s.generateBase64Config(user, inbounds)
	}
}

func (s *SubscriptionService) getUserInbounds(uuid string) (*model.User, []model.Inbound, error) {
	var user model.User
	err := s.db.DB.QueryRow(`
		SELECT id, uuid, username, traffic_limit_bytes, traffic_used_bytes, expire_at, status
		FROM users WHERE uuid = ? AND status = 'active'
	`, uuid).Scan(
		&user.ID, &user.UUID, &user.Username, 
		&user.TrafficLimitBytes, &user.TrafficUsedBytes, 
		&user.ExpireAt, &user.Status,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("user not found or inactive")
	}

	// Get inbounds accessible by this user (via squad or global)
	rows, err := s.db.DB.Query(`
		SELECT id, tag, protocol, port, settings, stream_settings
		FROM inbounds 
		WHERE is_active = 1 
		AND (
			json_array_length(squad_ids) = 0 
			OR EXISTS (
				SELECT 1 FROM json_each(squad_ids) 
				WHERE value = (SELECT squad_id FROM users WHERE uuid = ?)
			)
		)
	`, uuid)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var inbounds []model.Inbound
	for rows.Next() {
		var inbound model.Inbound
		err := rows.Scan(&inbound.ID, &inbound.Tag, &inbound.Protocol, 
			&inbound.Port, &inbound.Settings, &inbound.StreamSettings)
		if err != nil {
			continue
		}
		inbounds = append(inbounds, inbound)
	}

	return &user, inbounds, nil
}

func detectFormatFromUA(ua string) string {
	uaLower := strings.ToLower(ua)
	
	if strings.Contains(uaLower, "clash") {
		return "clash"
	}
	if strings.Contains(uaLower, "sing-box") || strings.Contains(uaLower, "singbox") {
		return "singbox"
	}
	if strings.Contains(uaLower, "shadowrocket") {
		return "base64"
	}
	if strings.Contains(uaLower, "surge") {
		return "clash"
	}
	
	return "base64"
}

func (s *SubscriptionService) generateClashConfig(user *model.User, inbounds []model.Inbound) ([]byte, string, error) {
	config := map[string]interface{}{
		"mixed-port": 7890,
		"allow-lan":  false,
		"mode":       "rule",
		"log-level":  "info",
		"proxies":    []interface{}{},
		"proxy-groups": []map[string]interface{}{
			{
				"name":     "Proxy",
				"type":     "select",
				"proxies":  []string{"auto"},
			},
			{
				"name":     "auto",
				"type":     "url-test",
				"url":      "http://www.gstatic.com/generate_204",
				"interval": 300,
				"proxies":  []string{},
			},
		},
		"rules": []string{
			"GEOIP,LAN,DIRECT",
			"GEOIP,CN,DIRECT",
			"MATCH,Proxy",
		},
	}

	var proxies []map[string]interface{}
	var proxyNames []string

	for _, inbound := range inbounds {
		proxy, name, err := s.inboundToClashProxy(inbound, user.UUID)
		if err != nil {
			continue
		}
		proxies = append(proxies, proxy)
		proxyNames = append(proxyNames, name)
	}

	config["proxies"] = proxies
	config["proxy-groups"][0]["proxies"] = append([]string{"auto"}, proxyNames...)
	config["proxy-groups"][1]["proxies"] = proxyNames

	data, err := yaml.Marshal(config)
	if err != nil {
		return nil, "", err
	}

	return data, "application/x-yaml", nil
}

func (s *SubscriptionService) generateSingBoxConfig(user *model.User, inbounds []model.Inbound) ([]byte, string, error) {
	config := map[string]interface{}{
		"log": map[string]interface{}{
			"level": "info",
		},
		"inbounds": []interface{}{
			map[string]interface{}{
				"type": "tun",
				"inet4_address": "172.19.0.1/30",
				"mtu": 9000,
				"auto_route": true,
				"strict_route": true,
			},
		},
		"outbounds": []interface{}{},
		"route": map[string]interface{}{
			"rules": []map[string]interface{}{
				{"ip_is_private": true, "outbound": "direct"},
				{"geoip": []string{"cn"}, "outbound": "direct"},
				{"outbound": "any"},
			},
		},
	}

	var outbounds []map[string]interface{}
	for _, inbound := range inbounds {
		outbound, err := s.inboundToSingBoxOutbound(inbound, user.UUID)
		if err != nil {
			continue
		}
		outbounds = append(outbounds, outbound)
	}

	config["outbounds"] = outbounds

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return nil, "", err
	}

	return data, "application/json", nil
}

func (s *SubscriptionService) generateBase64Config(user *model.User, inbounds []model.Inbound) ([]byte, string, error) {
	var links []string

	for _, inbound := range inbounds {
		link, err := s.inboundToLink(inbound, user.UUID)
		if err != nil {
			continue
		}
		links = append(links, link)
	}

	plainText := strings.Join(links, "\n")
	encoded := base64.StdEncoding.EncodeToString([]byte(plainText))

	return []byte(encoded), "text/plain", nil
}

func (s *SubscriptionService) generateRawJSONConfig(user *model.User, inbounds []model.Inbound) ([]byte, string, error) {
	var links []string

	for _, inbound := range inbounds {
		link, err := s.inboundToLink(inbound, user.UUID)
		if err != nil {
			continue
		}
		links = append(links, link)
	}

	data, err := json.MarshalIndent(map[string]interface{}{
		"links": links,
		"user": map[string]interface{}{
			"username":         user.Username,
			"traffic_used":     user.TrafficUsedBytes,
			"traffic_limit":    user.TrafficLimitBytes,
			"expire_at":        user.ExpireAt,
		},
	}, "", "  ")

	if err != nil {
		return nil, "", err
	}

	return data, "application/json", nil
}

// Helper methods to convert inbound to various client formats
func (s *SubscriptionService) inboundToClashProxy(inbound model.Inbound, uuid string) (map[string]interface{}, string, error) {
	// Implementation depends on protocol (VLESS, VMess, Trojan, etc.)
	// This is a simplified example for VLESS
	var settings map[string]interface{}
	json.Unmarshal(inbound.Settings, &settings)

	name := fmt.Sprintf("%s-%s", inbound.Protocol, inbound.Tag)
	
	proxy := map[string]interface{}{
		"name":   name,
		"type":   inbound.Protocol,
		"server": "your-domain.com", // Should be node address
		"port":   inbound.Port,
		"uuid":   uuid,
	}

	return proxy, name, nil
}

func (s *SubscriptionService) inboundToSingBoxOutbound(inbound model.Inbound, uuid string) (map[string]interface{}, error) {
	outbound := map[string]interface{}{
		"type":     inbound.Protocol,
		"tag":      inbound.Tag,
		"server":   "your-domain.com",
		"server_port": inbound.Port,
		"uuid":     uuid,
	}

	return outbound, nil
}

func (s *SubscriptionService) inboundToLink(inbound model.Inbound, uuid string) (string, error) {
	// Generate standard proxy link (vless://, vmess://, trojan://, etc.)
	// Example for VLESS
	return fmt.Sprintf("vless://%s@your-domain.com:%d?encryption=none&type=tcp#%s", 
		uuid, inbound.Port, inbound.Tag), nil
}
