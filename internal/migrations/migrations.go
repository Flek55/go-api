package migrations

import (
	"bookings-api/internal/repository/postgres/model"

	"gorm.io/gorm"
)

func Run(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&model.User{},
		&model.Room{},
		&model.Schedule{},
		&model.Booking{},
		&model.Slot{},
	); err != nil {
		return err
	}

	return db.Exec(`
		CREATE UNIQUE INDEX IF NOT EXISTS idx_bookings_active_slot_unique
		ON bookings (slot_id)
		WHERE status = 'active'
	`).Error
}
