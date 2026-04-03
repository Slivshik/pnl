package service

import (
	"time"

	"github.com/litexray/panel/internal/model"

	"gorm.io/gorm"
)

type BillingService struct {
	db *gorm.DB
}

func NewBillingService(db *gorm.DB) *BillingService {
	return &BillingService{db: db}
}

func (s *BillingService) CreatePlan(plan *model.Plan) error {
	return s.db.Create(plan).Error
}

func (s *BillingService) GetPlan(id uint) (*model.Plan, error) {
	var plan model.Plan
	err := s.db.First(&plan, id).Error
	if err != nil {
		return nil, err
	}
	return &plan, nil
}

func (s *BillingService) ListPlans(activeOnly bool) ([]model.Plan, error) {
	query := s.db.Model(&model.Plan{})
	if activeOnly {
		query = query.Where("is_active = ?", true)
	}
	var plans []model.Plan
	err := query.Order("price ASC").Find(&plans).Error
	return plans, err
}

func (s *BillingService) UpdatePlan(plan *model.Plan) error {
	return s.db.Save(plan).Error
}

func (s *BillingService) DeletePlan(id uint) error {
	return s.db.Delete(&model.Plan{}, id).Error
}

func (s *BillingService) CreateOrder(order *model.Order) error {
	return s.db.Create(order).Error
}

func (s *BillingService) GetOrder(id uint) (*model.Order, error) {
	var order model.Order
	err := s.db.Preload("User").Preload("Plan").First(&order, id).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (s *BillingService) ListOrders(status string) ([]model.Order, error) {
	query := s.db.Model(&model.Order{}).Preload("User").Preload("Plan")
	if status != "" {
		query = query.Where("status = ?", status)
	}
	var orders []model.Order
	err := query.Order("created_at DESC").Find(&orders).Error
	return orders, err
}

func (s *BillingService) UpdateOrder(order *model.Order) error {
	return s.db.Save(order).Error
}

func (s *BillingService) MarkOrderPaid(id uint, transactionID, gateway string) (*model.Order, error) {
	order, err := s.GetOrder(id)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	order.Status = "paid"
	order.TransactionID = transactionID
	order.PaymentGateway = gateway
	order.PaidAt = &now

	if err := s.UpdateOrder(order); err != nil {
		return nil, err
	}

	return order, nil
}
