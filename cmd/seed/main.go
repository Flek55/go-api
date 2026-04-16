package main

import (
	"bookings-api/internal/app"
	"bookings-api/internal/auth"
	"bookings-api/internal/config"
	"bookings-api/internal/migrations"
	"bookings-api/internal/repository/postgres/model"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const seedDays = 7

func main() {
	cfg, err := config.InitConfig()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	db, err := app.NewPostgresDatabase(cfg.Dsn)
	if err != nil {
		log.Fatalf("database connection error: %v", err)
	}

	if err := migrations.Run(db); err != nil {
		log.Fatalf("migration error: %v", err)
	}

	if err := seed(db); err != nil {
		log.Fatalf("seed error: %v", err)
	}

	log.Println("seed completed successfully")
}

func seed(db *gorm.DB) error {
	adminEmail := "admin@example.com"
	userEmail := "user@example.com"
	room1Desc := "Main meeting room"
	room2Desc := "Small focus room"
	room1Cap := 10
	room2Cap := 4

	admin := model.User{
		ID:    auth.DummyAdminID,
		Email: adminEmail,
		Role:  model.RoleAdmin,
	}
	user := model.User{
		ID:    auth.DummyUserID,
		Email: userEmail,
		Role:  model.RoleUser,
	}

	room1 := model.Room{
		ID:          uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"),
		Name:        "Atlas",
		Description: &room1Desc,
		Capacity:    &room1Cap,
	}
	room2 := model.Room{
		ID:          uuid.MustParse("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"),
		Name:        "Focus",
		Description: &room2Desc,
		Capacity:    &room2Cap,
	}

	schedule1 := model.Schedule{
		ID:         uuid.MustParse("cccccccc-cccc-cccc-cccc-cccccccccccc"),
		RoomID:     room1.ID,
		DaysOfWeek: pq.Int32Array{1, 2, 3, 4, 5},
		StartTime:  "09:00",
		EndTime:    "12:00",
	}
	schedule2 := model.Schedule{
		ID:         uuid.MustParse("dddddddd-dddd-dddd-dddd-dddddddddddd"),
		RoomID:     room2.ID,
		DaysOfWeek: pq.Int32Array{1, 2, 3, 4, 5},
		StartTime:  "13:00",
		EndTime:    "16:00",
	}

	return db.Transaction(func(tx *gorm.DB) error {
		if err := upsertUsers(tx, []model.User{admin, user}); err != nil {
			return err
		}
		if err := upsertRooms(tx, []model.Room{room1, room2}); err != nil {
			return err
		}
		if err := upsertSchedules(tx, []model.Schedule{schedule1, schedule2}); err != nil {
			return err
		}

		todayUTC := time.Now().UTC().Truncate(24 * time.Hour)
		slots := append(generateSlots(schedule1, todayUTC, seedDays), generateSlots(schedule2, todayUTC, seedDays)...)
		if err := insertSlotsIgnoreConflicts(tx, slots); err != nil {
			return err
		}

		bookings, err := buildSeedBookings(tx, user.ID, room1.ID, todayUTC)
		if err != nil {
			return err
		}
		if err := upsertBookings(tx, bookings); err != nil {
			return err
		}

		return nil
	})
}

func upsertUsers(db *gorm.DB, users []model.User) error {
	return db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"email",
			"role",
		}),
	}).Create(&users).Error
}

func upsertRooms(db *gorm.DB, rooms []model.Room) error {
	return db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"name",
			"description",
			"capacity",
		}),
	}).Create(&rooms).Error
}

func upsertSchedules(db *gorm.DB, schedules []model.Schedule) error {
	return db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "room_id"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"id",
			"days_of_week",
			"start_time",
			"end_time",
		}),
	}).Create(&schedules).Error
}

func insertSlotsIgnoreConflicts(db *gorm.DB, slots []model.Slot) error {
	if len(slots) == 0 {
		return nil
	}
	return db.Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "room_id"},
			{Name: "start"},
		},
		DoNothing: true,
	}).Create(&slots).Error
}

func upsertBookings(db *gorm.DB, bookings []model.Booking) error {
	if len(bookings) == 0 {
		return nil
	}
	return db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"slot_id",
			"user_id",
			"status",
			"conference_link",
		}),
	}).Create(&bookings).Error
}

func buildSeedBookings(db *gorm.DB, userID, roomID uuid.UUID, day time.Time) ([]model.Booking, error) {
	windowStart := day
	windowEnd := day.AddDate(0, 0, seedDays)

	var slots []model.Slot
	if err := db.
		Where("room_id = ? AND start >= ? AND start < ?", roomID, windowStart, windowEnd).
		Order("start ASC").
		Find(&slots).Error; err != nil {
		return nil, err
	}

	bookings := make([]model.Booking, 0, 2)
	if len(slots) > 0 {
		bookings = append(bookings, model.Booking{
			ID:     uuid.MustParse("eeeeeeee-eeee-eeee-eeee-eeeeeeeeeeee"),
			SlotID: slots[0].ID,
			UserID: userID,
			Status: model.StatusActive,
		})
	}
	if len(slots) > 1 {
		bookings = append(bookings, model.Booking{
			ID:     uuid.MustParse("ffffffff-ffff-ffff-ffff-ffffffffffff"),
			SlotID: slots[1].ID,
			UserID: userID,
			Status: model.StatusCancelled,
		})
	}

	return bookings, nil
}

func generateSlots(schedule model.Schedule, fromDate time.Time, days int) []model.Slot {
	startHour, startMinute := mustParseClock(schedule.StartTime)
	endHour, endMinute := mustParseClock(schedule.EndTime)

	allowedDays := make(map[int32]struct{}, len(schedule.DaysOfWeek))
	for _, day := range schedule.DaysOfWeek {
		allowedDays[day] = struct{}{}
	}

	baseDate := time.Date(fromDate.Year(), fromDate.Month(), fromDate.Day(), 0, 0, 0, 0, time.UTC)
	slots := make([]model.Slot, 0)

	for offset := 0; offset < days; offset++ {
		currentDate := baseDate.AddDate(0, 0, offset)
		if _, ok := allowedDays[toAPIDayOfWeek(currentDate.Weekday())]; !ok {
			continue
		}

		windowStart := time.Date(currentDate.Year(), currentDate.Month(), currentDate.Day(), startHour, startMinute, 0, 0, time.UTC)
		windowEnd := time.Date(currentDate.Year(), currentDate.Month(), currentDate.Day(), endHour, endMinute, 0, 0, time.UTC)

		for current := windowStart; current.Before(windowEnd); current = current.Add(30 * time.Minute) {
			slotID := uuid.NewSHA1(schedule.RoomID, []byte(current.Format(time.RFC3339)))
			slots = append(slots, model.Slot{
				ID:     slotID,
				RoomID: schedule.RoomID,
				Start:  current,
				End:    current.Add(30 * time.Minute),
			})
		}
	}

	return slots
}

func mustParseClock(value string) (int, int) {
	parsed, err := time.Parse("15:04", value)
	if err != nil {
		log.Fatalf("invalid clock %q: %v", value, err)
	}
	return parsed.Hour(), parsed.Minute()
}

func toAPIDayOfWeek(weekday time.Weekday) int32 {
	if weekday == time.Sunday {
		return 7
	}
	return int32(weekday)
}
