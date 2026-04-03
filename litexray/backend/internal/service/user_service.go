package service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"github.com/litexray/panel/internal/model"

	"gorm.io/gorm"
)

type UserService struct {
	db *gorm.DB
}

func NewUserService(db *gorm.DB) *UserService {
	return &UserService{db: db}
}

// GetDB returns the database instance (for handler access)
func (s *UserService) GetDB() *gorm.DB {
	return s.db
}

func (s *UserService) Create(user *model.User) error {
	if user.UUID == "" {
		uuid, err := generateUUID()
		if err != nil {
			return err
		}
		user.UUID = uuid
	}

	if user.ExpireAt == 0 {
		user.ExpireAt = time.Now().AddDate(1, 0, 0).Unix() // Default 1 year
	}

	return s.db.Create(user).Error
}

func (s *UserService) GetByID(id uint) (*model.User, error) {
	var user model.User
	err := s.db.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *UserService) GetByUUID(uuid string) (*model.User, error) {
	var user model.User
	err := s.db.Where("uuid = ?", uuid).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *UserService) GetByUsername(username string) (*model.User, error) {
	var user model.User
	err := s.db.Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *UserService) List(filters UserFilters) ([]model.User, int64, error) {
	var users []model.User
	query := s.db.Model(&model.User{})

	// Apply filters
	if filters.Status != "" {
		query = query.Where("status = ?", filters.Status)
	}
	if filters.Search != "" {
		query = query.Where("username LIKE ? OR email LIKE ?", "%"+filters.Search+"%", "%"+filters.Search+"%")
	}
	if filters.NodeID > 0 {
		// Filter by node assignment (via subscription plans)
		query = query.Joins("JOIN subscription_plans ON ...") // Simplified
	}

	// Get total count
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Pagination
	if filters.Page > 0 && filters.PageSize > 0 {
		offset := (filters.Page - 1) * filters.PageSize
		query = query.Offset(offset).Limit(filters.PageSize)
	}

	// Order
	query = query.Order("created_at DESC")

	err := query.Find(&users).Error
	return users, total, err
}

func (s *UserService) Update(user *model.User) error {
	return s.db.Save(user).Error
}

func (s *UserService) Delete(id uint) error {
	return s.db.Delete(&model.User{}, id).Error
}

func (s *UserService) BulkDelete(ids []uint) error {
	return s.db.Delete(&model.User{}, ids).Error
}

func (s *UserService) BulkUpdateStatus(ids []uint, status string) error {
	return s.db.Model(&model.User{}).Where("id IN ?", ids).Update("status", status).Error
}

func (s *UserService) ResetTraffic(id uint) error {
	return s.db.Model(&model.User{}).Where("id = ?", id).Update("traffic_used_bytes", 0).Error
}

func (s *UserService) AddTraffic(id uint, bytes int64) error {
	return s.db.Model(&model.User{}).Where("id = ?", id).Update("traffic_used_bytes", gorm.Expr("traffic_used_bytes + ?", bytes)).Error
}

func (s *UserService) CheckAndDisableExpired() error {
	now := time.Now().Unix()
	return s.db.Model(&model.User{}).
		Where("status = 'active' AND expire_at < ?", now).
		Update("status", "expired").Error
}

func (s *UserService) CheckAndDisableTrafficExceeded() error {
	return s.db.Model(&model.User{}).
		Where("status = 'active' AND traffic_limit_bytes > 0 AND traffic_used_bytes >= traffic_limit_bytes").
		Update("status", "disabled").Error
}

func (s *UserService) GetStats() (UserStats, error) {
	var stats UserStats

	// Total users
	s.db.Model(&model.User{}).Count(&stats.TotalUsers)

	// Active users
	s.db.Model(&model.User{}).Where("status = 'active'").Count(&stats.ActiveUsers)

	// Expired users
	s.db.Model(&model.User{}).Where("status = 'expired'").Count(&stats.ExpiredUsers)

	// Disabled users
	s.db.Model(&model.User{}).Where("status = 'disabled'").Count(&stats.DisabledUsers)

	return stats, nil
}

type UserFilters struct {
	Status   string
	Search   string
	NodeID   uint
	Page     int
	PageSize int
}

type UserStats struct {
	TotalUsers    int64 `json:"total_users"`
	ActiveUsers   int64 `json:"active_users"`
	ExpiredUsers  int64 `json:"expired_users"`
	DisabledUsers int64 `json:"disabled_users"`
}

func generateUUID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	
	// Set version (4) and variant bits
	bytes[6] = (bytes[6] & 0x0f) | 0x40
	bytes[8] = (bytes[8] & 0x3f) | 0x80

	return hex.EncodeToString(bytes), nil
}

// Errors
var (
	ErrUserNotFound = errors.New("user not found")
	ErrUserExists   = errors.New("user already exists")
)
