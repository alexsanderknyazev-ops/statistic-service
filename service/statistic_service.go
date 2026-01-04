package service

import (
	"fmt"
	"log"
	"statistic-service/database"
	"statistic-service/module"
	"sync"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var statsMutex sync.Mutex

func GetOrCreateStatistics(name string) (module.Statistics, error) {
	statsMutex.Lock()
	defer statsMutex.Unlock()

	db := database.GetDB()
	if db == nil {
		return module.Statistics{}, fmt.Errorf("database not initialized")
	}

	var stats module.Statistics

	err := db.Transaction(func(tx *gorm.DB) error {
		result := tx.Where("name_item = ?", name).First(&stats)

		if result.Error != nil && result.Error == gorm.ErrRecordNotFound {
			stats = module.Statistics{
				NameItem:  name,
				CountWith: 1,
			}

			if err := tx.Create(&stats).Error; err != nil {
				return err
			}
			log.Printf("Created new statistics record for: %s", name)
		} else if result.Error == nil {
			stats.Increment()
			if err := tx.Save(&stats).Error; err != nil {
				return err
			}
			log.Printf("Updated statistics for: %s, count: %d", name, stats.CountWith)
		} else {
			return result.Error
		}

		return nil
	})

	return stats, err
}

func IncrementStatistics(name string) error {
	statsMutex.Lock()
	defer statsMutex.Unlock()

	db := database.GetDB()
	if db == nil {
		return fmt.Errorf("database not initialized")
	}

	result := db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "name_item"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"count_with": gorm.Expr("statistic.count_with + 1"),
			"updated_at": time.Now(),
		}),
	}).Create(&module.Statistics{
		NameItem:  name,
		CountWith: 1,
	})

	return result.Error
}

func GetStatistics(name string) (module.Statistics, error) {
	db := database.GetDB()
	if db == nil {
		return module.Statistics{}, fmt.Errorf("database not initialized")
	}

	var stats module.Statistics
	result := db.Where("name_item = ?", name).First(&stats)
	return stats, result.Error
}

func GetAllStatistics() ([]module.Statistics, error) {
	db := database.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database not initialized")
	}

	var stats []module.Statistics
	result := db.Order("count_with DESC").Find(&stats)
	return stats, result.Error
}

func ResetStatistics(name string) error {
	db := database.GetDB()
	if db == nil {
		return fmt.Errorf("database not initialized")
	}

	result := db.Model(&module.Statistics{}).
		Where("name_item = ?", name).
		Update("count_with", 0)

	return result.Error
}
func GetTopItemLimit(limit int64) ([]module.Statistics, error) {
	db := database.GetDB()

	if db == nil {
		return nil, fmt.Errorf("database not initialized")
	}

	var topModules []module.Statistics

	result := db.Limit(int(limit)).Order("count_with DESC").Find(&topModules)

	return topModules, result.Error
}
