package service

import (
	"time"

	"github.com/litexray/panel/internal/model"

	"gorm.io/gorm"
)

type StatsService struct {
	db *gorm.DB
}

func NewStatsService(db *gorm.DB) *StatsService {
	return &StatsService{db: db}
}

func (s *StatsService) ReportTraffic(userID, nodeID uint, bytesUp, bytesDown int64) error {
	now := time.Now().Unix()
	// Round to day
	dayStart := time.Unix(now, 0).Truncate(24 * time.Hour).Unix()

	// Update or insert traffic log
	var log model.TrafficLog
	result := s.db.Where("user_id = ? AND node_id = ? AND logged_at = ?", userID, nodeID, dayStart).FirstOrCreate(&log, model.TrafficLog{
		UserID:   userID,
		NodeID:   nodeID,
		LoggedAt: dayStart,
	})

	if result.Error != nil {
		return result.Error
	}

	// Update bytes
	return s.db.Model(&model.TrafficLog{}).Where("id = ?", log.ID).UpdateColumns(map[string]interface{}{
		"bytes_up":   gorm.Expr("bytes_up + ?", bytesUp),
		"bytes_down": gorm.Expr("bytes_down + ?", bytesDown),
	}).Error
}

func (s *StatsService) GetUserTraffic(userID uint, days int) ([]TrafficDay, error) {
	if days <= 0 {
		days = 30
	}

	startDate := time.Now().AddDate(0, 0, -days).Unix()

	var logs []model.TrafficLog
	err := s.db.Where("user_id = ? AND logged_at >= ?", userID, startDate).
		Order("logged_at ASC").
		Find(&logs).Error

	if err != nil {
		return nil, err
	}

	result := make([]TrafficDay, 0, len(logs))
	for _, log := range logs {
		result = append(result, TrafficDay{
			Date:      time.Unix(log.LoggedAt, 0).Format("2006-01-02"),
			BytesUp:   log.BytesUp,
			BytesDown: log.BytesDown,
			Total:     log.BytesUp + log.BytesDown,
		})
	}

	return result, nil
}

func (s *StatsService) GetGlobalBandwidth(days int) (GlobalBandwidth, error) {
	if days <= 0 {
		days = 30
	}

	startDate := time.Now().AddDate(0, 0, -days).Unix()

	var total struct {
		Up   int64 `gorm:"column:total_up"`
		Down int64 `gorm:"column:total_down"`
	}

	err := s.db.Model(&model.TrafficLog{}).
		Where("logged_at >= ?", startDate).
		Select("SUM(bytes_up) as total_up, SUM(bytes_down) as total_down").
		Scan(&total).Error

	return GlobalBandwidth{
		TotalUp:   total.Up,
		TotalDown: total.Down,
		Total:     total.Up + total.Down,
	}, err
}

func (s *StatsService) GetTopUsers(limit int) ([]TopUser, error) {
	if limit <= 0 {
		limit = 10
	}

	var users []TopUser
	err := s.db.Model(&model.User{}).
		Select("users.id, users.username, users.traffic_used_bytes, users.traffic_limit_bytes").
		Order("users.traffic_used_bytes DESC").
		Limit(limit).
		Find(&users).Error

	return users, err
}

func (s *StatsService) AggregateDailyTraffic() error {
	// This would be called by a cron job to aggregate traffic
	// For now, it's a placeholder
	return nil
}

type TrafficDay struct {
	Date      string `json:"date"`
	BytesUp   int64  `json:"bytes_up"`
	BytesDown int64  `json:"bytes_down"`
	Total     int64  `json:"total"`
}

type GlobalBandwidth struct {
	TotalUp   int64 `json:"total_up"`
	TotalDown int64 `json:"total_down"`
	Total     int64 `json:"total"`
}

type TopUser struct {
	ID                uint   `json:"id"`
	Username          string `json:"username"`
	TrafficUsedBytes  int64  `json:"traffic_used_bytes"`
	TrafficLimitBytes int64  `json:"traffic_limit_bytes"`
}
