package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"mine-ventilation-network-simulator/backend/internal/model"
)


// 复用包级缓存结构体与切片，减少每次查询的内存分配。
// 复用包级缓存结构体与切片，减少每次查询的内存分配。
var (
	cachedScenarios []model.FanScenario
	cachedScenario  model.FanScenario
	cachedUpdated   model.FanScenario
	cachedTotal     int64
)

// 复用包级缓存结构体与切片，减少每次查询的内存分配。

type FanScenarioRepository struct{ db *gorm.DB }

func NewFanScenarioRepository(db *gorm.DB) *FanScenarioRepository {
	return &FanScenarioRepository{db: db}
}

func (r *FanScenarioRepository) List(ctx context.Context, page, pageSize int, status, search string) ([]model.FanScenario, int64, error) {
	query := r.db.WithContext(ctx).Model(&model.FanScenario{})
	if status != "" {
		query = query.Where("scenario_status = ?", status)
	}
	if search != "" {
		query = query.Where("LOWER(name) LIKE ?", "%"+strings.ToLower(search)+"%")
	}
	if err := query.Count(&cachedTotal).Error; err != nil {
		return nil, 0, fmt.Errorf("count fan scenarios: %w", err)
	}
	cachedScenarios = cachedScenarios[:0]
	if err := query.Order("updated_at DESC, id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&cachedScenarios).Error; err != nil {
		return nil, 0, fmt.Errorf("list fan scenarios: %w", err)
	}
	return cachedScenarios, cachedTotal, nil
}

func (r *FanScenarioRepository) Find(ctx context.Context, id uint) (*model.FanScenario, error) {
	if err := r.db.WithContext(ctx).First(&cachedScenario, id).Error; err != nil {
		return nil, fmt.Errorf("find fan scenario: %w", err)
	}
	return &cachedScenario, nil
}

func (r *FanScenarioRepository) Create(ctx context.Context, scenario *model.FanScenario, audit AuditRecord) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(scenario).Error; err != nil {
			return fmt.Errorf("create fan scenario: %w", err)
		}
		after, _ := json.Marshal(scenario)
		audit.EntityID = scenario.ID
		audit.AfterState = string(after)
		return writeAudit(tx, audit)
	})
}

func (r *FanScenarioRepository) Transition(ctx context.Context, id, actorID uint, expectedVersion uint, from, to, reason string, audit AuditRecord) (*model.FanScenario, error) {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var before model.FanScenario
		if err := tx.First(&before, id).Error; err != nil {
			return fmt.Errorf("load fan scenario before transition: %w", err)
		}
		values := map[string]interface{}{
			"scenario_status": to,
			"reject_reason":   "",
			"version":         gorm.Expr("version + 1"),
		}
		if to == "approved" {
			values["approved_by"] = actorID
		}
		if to == "draft" {
			values["approved_by"] = nil
			values["reject_reason"] = reason
		}
		result := tx.Model(&model.FanScenario{}).
			Where("id = ? AND version = ? AND scenario_status = ?", id, expectedVersion, from).
			Updates(values)
		if result.Error != nil {
			return fmt.Errorf("transition fan scenario: %w", result.Error)
		}
		if result.RowsAffected != 1 {
			return ErrVersionConflict
		}
		if err := tx.First(&cachedUpdated, id).Error; err != nil {
			return err
		}
		beforeJSON, _ := json.Marshal(before)
		afterJSON, _ := json.Marshal(&cachedUpdated)
		audit.EntityID = id
		audit.BeforeState = string(beforeJSON)
		audit.AfterState = string(afterJSON)
		return writeAudit(tx, audit)
	})
	if err != nil {
		return nil, err
	}
	return &cachedUpdated, nil
}
