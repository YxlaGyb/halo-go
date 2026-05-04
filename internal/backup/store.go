package backup

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"gorm.io/gorm"

	"openolah/internal/extension/resource"
)

const BackupStorePrefix = "migration.halo.run/v1alpha1/Backup/"

type ExtensionStoreBackup struct {
	db *gorm.DB
}

func NewExtensionStoreBackup(db *gorm.DB) *ExtensionStoreBackup {
	return &ExtensionStoreBackup{db: db}
}

func (s *ExtensionStoreBackup) ExportAllExtensionStores(ctx context.Context, writer io.Writer) (int, int, error) {
	var total, excluded int

	encoder := json.NewEncoder(writer)

	batchSize := 100
	cursor := ""

	for {
		var records []resource.ExtensionStoreRecord

		query := s.db.WithContext(ctx).Model(&resource.ExtensionStoreRecord{}).
			Order("name ASC").
			Limit(batchSize)

		if cursor != "" {
			query = query.Where("name > ?", cursor)
		}

		if err := query.Find(&records).Error; err != nil {
			return total, excluded, fmt.Errorf("failed to fetch extension stores: %w", err)
		}

		if len(records) == 0 {
			break
		}

		for _, record := range records {
			cursor = record.Name

			if isInBlocklist(record.Name) {
				excluded++
				continue
			}

			if err := encoder.Encode(record); err != nil {
				return total, excluded, fmt.Errorf("failed to encode record: %w", err)
			}
			total++
		}
	}

	return total, excluded, nil
}

func (s *ExtensionStoreBackup) ImportExtensionStores(ctx context.Context, reader io.Reader) (int, error) {
	var total int

	decoder := json.NewDecoder(reader)

	return total, s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 清除所有现有数据（包括用户数据，因为备份中已包含）
		if err := tx.Where("1 = 1").Delete(&resource.ExtensionStoreRecord{}).Error; err != nil {
			return fmt.Errorf("failed to clear extension stores: %w", err)
		}

		batchSize := 100
		batch := make([]resource.ExtensionStoreRecord, 0, batchSize)

		for {
			var record resource.ExtensionStoreRecord
			if err := decoder.Decode(&record); err != nil {
				if err == io.EOF {
					break
				}
				return fmt.Errorf("failed to decode record: %w", err)
			}

			if isInBlocklist(record.Name) {
				continue
			}

			record.Version = 0
			record.CreationTimestamp = time.Now()

			batch = append(batch, record)

			if len(batch) >= batchSize {
				if err := tx.Create(&batch).Error; err != nil {
					return fmt.Errorf("failed to insert batch: %w", err)
				}
				total += len(batch)
				batch = batch[:0]
			}
		}

		if len(batch) > 0 {
			if err := tx.Create(&batch).Error; err != nil {
				return fmt.Errorf("failed to insert final batch: %w", err)
			}
			total += len(batch)
		}

		return nil
	})
}

func (s *ExtensionStoreBackup) ExportToFile(ctx context.Context, filepath string) (int, int, error) {
	file, err := os.Create(filepath)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	defer writer.Flush()

	return s.ExportAllExtensionStores(ctx, writer)
}

func (s *ExtensionStoreBackup) ImportFromFile(ctx context.Context, filepath string) (int, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return 0, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	return s.ImportExtensionStores(ctx, file)
}

func isInBlocklist(name string) bool {
	return strings.HasPrefix(name, BackupStorePrefix)
}
