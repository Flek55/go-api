package http

import (
	"bookings-api/internal/app"
	"bookings-api/internal/auth"
	"bookings-api/internal/config"
	"bookings-api/internal/domain"
	"bookings-api/internal/http/handler"
	"bookings-api/internal/http/middleware"
	"bookings-api/internal/migrations"
	"bookings-api/internal/repository/postgres"
	"bookings-api/internal/service"
	"bytes"
	"encoding/json"
	"fmt"
	stdhttp "net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func TestIntegrationCreateRoomScheduleAndBooking(t *testing.T) {
	testEnv := newIntegrationTestEnv(t)

	adminToken := testEnv.dummyLogin(t, domain.RoleAdmin)
	userToken := testEnv.dummyLogin(t, domain.RoleUser)

	room := testEnv.createRoom(t, adminToken, "Integration Room")
	targetDate := time.Now().UTC().Truncate(24*time.Hour).AddDate(0, 0, 1)

	testEnv.createSchedule(t, adminToken, room.ID, targetDate, "09:00", "10:00")

	slots := testEnv.listSlots(t, userToken, room.ID, targetDate)
	if len(slots) == 0 {
		t.Fatal("expected at least one available slot")
	}

	booking := testEnv.createBooking(t, userToken, slots[0].ID)
	if booking.Status != "active" {
		t.Fatalf("expected booking status active, got %s", booking.Status)
	}
	if booking.UserID != auth.DummyUserID {
		t.Fatalf("expected booking user %s, got %s", auth.DummyUserID, booking.UserID)
	}
}

func TestIntegrationCancelBooking(t *testing.T) {
	testEnv := newIntegrationTestEnv(t)

	adminToken := testEnv.dummyLogin(t, domain.RoleAdmin)
	userToken := testEnv.dummyLogin(t, domain.RoleUser)

	room := testEnv.createRoom(t, adminToken, "Cancel Booking Room")
	targetDate := time.Now().UTC().Truncate(24*time.Hour).AddDate(0, 0, 1)

	testEnv.createSchedule(t, adminToken, room.ID, targetDate, "11:00", "12:00")

	slots := testEnv.listSlots(t, userToken, room.ID, targetDate)
	if len(slots) == 0 {
		t.Fatal("expected at least one available slot")
	}

	booking := testEnv.createBooking(t, userToken, slots[0].ID)
	cancelled := testEnv.cancelBooking(t, userToken, booking.ID)
	if cancelled.Status != "cancelled" {
		t.Fatalf("expected booking status cancelled, got %s", cancelled.Status)
	}

	cancelledAgain := testEnv.cancelBooking(t, userToken, booking.ID)
	if cancelledAgain.Status != "cancelled" {
		t.Fatalf("expected idempotent cancelled status, got %s", cancelledAgain.Status)
	}
}

func TestIntegrationRegisterAndLogin(t *testing.T) {
	testEnv := newIntegrationTestEnv(t)

	email := fmt.Sprintf("user-%d@example.com", time.Now().UnixNano())
	user := testEnv.register(t, email, "secret12", domain.RoleUser)
	if user.Email != email {
		t.Fatalf("expected email %s, got %s", email, user.Email)
	}
	if user.Role != string(domain.RoleUser) {
		t.Fatalf("expected role user, got %s", user.Role)
	}

	token := testEnv.login(t, email, "secret12")
	if token == "" {
		t.Fatal("expected non-empty token")
	}
}

type integrationTestEnv struct {
	router *gin.Engine
	db     *gorm.DB
}

func newIntegrationTestEnv(t *testing.T) *integrationTestEnv {
	t.Helper()
	gin.SetMode(gin.TestMode)

	cfg, err := config.InitConfig()
	if err != nil {
		t.Fatalf("config init failed: %v", err)
	}

	db, err := app.NewPostgresDatabase(cfg.Dsn)
	if err != nil {
		t.Skipf("integration db is unavailable: %v", err)
	}

	if err := migrations.Run(db); err != nil {
		t.Fatalf("migrations failed: %v", err)
	}

	if err := cleanupIntegrationDB(db); err != nil {
		t.Fatalf("cleanup failed: %v", err)
	}

	jwtManager := auth.NewJWTManager(cfg.JWTSecret)

	authRepo := postgres.NewAuthRepository(db)
	roomRepo := postgres.NewRoomRepository(db)
	scheduleRepo := postgres.NewScheduleRepository(db)
	slotRepo := postgres.NewSlotRepository(db)
	bookingRepo := postgres.NewBookingRepository(db)
	transactor := postgres.NewTransactor(db)

	authService := service.NewAuthSerice(authRepo, jwtManager)
	roomService := service.NewRoomService(roomRepo)
	scheduleService := service.NewScheduleService(scheduleRepo, roomRepo, slotRepo, transactor)
	slotService := service.NewSlotService(slotRepo, roomRepo, scheduleRepo)
	bookingService := service.NewBookingService(bookingRepo)

	authHandler := handler.NewAuthHandler(authService)
	roomHandler := handler.NewRoomHandler(roomService)
	scheduleHandler := handler.NewScheduleHandler(scheduleService)
	slotHandler := handler.NewSlotHandler(slotService)
	bookingHandler := handler.NewBookingHandler(bookingService)

	router := gin.New()
	router.POST("/register", authHandler.Register)
	router.POST("/login", authHandler.Login)
	router.POST("/dummyLogin", authHandler.DummyLogin)

	authorizedRooms := router.Group("/rooms", middleware.AuthMiddleWare(jwtManager))
	{
		authorizedRooms.POST("/create", roomHandler.CreateRoom)
		authorizedRooms.POST("/:roomId/schedule/create", scheduleHandler.CreateSchedule)
		authorizedRooms.GET("/:roomId/slots/list", slotHandler.GetSlots)
	}

	authorizedBookings := router.Group("/bookings", middleware.AuthMiddleWare(jwtManager))
	{
		authorizedBookings.POST("/create", bookingHandler.CreateBooking)
		authorizedBookings.POST("/:bookingId/cancel", bookingHandler.CancelBooking)
	}

	return &integrationTestEnv{
		router: router,
		db:     db,
	}
}

func cleanupIntegrationDB(db *gorm.DB) error {
	return db.Exec("TRUNCATE TABLE bookings, slots, schedules, rooms, users CASCADE").Error
}

func (e *integrationTestEnv) dummyLogin(t *testing.T, role domain.Role) string {
	t.Helper()

	body := map[string]string{"role": string(role)}
	rec := e.performJSONRequest(t, stdhttp.MethodPost, "/dummyLogin", "", body)
	if rec.Code != stdhttp.StatusOK {
		t.Fatalf("dummyLogin expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Token string `json:"token"`
	}
	decodeJSONResponse(t, rec, &resp)
	if resp.Token == "" {
		t.Fatal("expected non-empty token")
	}
	return resp.Token
}

func (e *integrationTestEnv) register(t *testing.T, email, password string, role domain.Role) struct {
	ID    uuid.UUID `json:"id"`
	Email string    `json:"email"`
	Role  string    `json:"role"`
} {
	t.Helper()

	body := map[string]any{
		"email":    email,
		"password": password,
		"role":     string(role),
	}
	rec := e.performJSONRequest(t, stdhttp.MethodPost, "/register", "", body)
	if rec.Code != stdhttp.StatusCreated {
		t.Fatalf("register expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		User struct {
			ID    uuid.UUID `json:"id"`
			Email string    `json:"email"`
			Role  string    `json:"role"`
		} `json:"user"`
	}
	decodeJSONResponse(t, rec, &resp)
	return resp.User
}

func (e *integrationTestEnv) login(t *testing.T, email, password string) string {
	t.Helper()

	body := map[string]any{
		"email":    email,
		"password": password,
	}
	rec := e.performJSONRequest(t, stdhttp.MethodPost, "/login", "", body)
	if rec.Code != stdhttp.StatusOK {
		t.Fatalf("login expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Token string `json:"token"`
	}
	decodeJSONResponse(t, rec, &resp)
	return resp.Token
}

func (e *integrationTestEnv) createRoom(t *testing.T, token string, name string) struct {
	ID uuid.UUID `json:"id"`
} {
	t.Helper()

	body := map[string]any{
		"name": name,
	}
	rec := e.performJSONRequest(t, stdhttp.MethodPost, "/rooms/create", token, body)
	if rec.Code != stdhttp.StatusCreated {
		t.Fatalf("create room expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Room struct {
			ID uuid.UUID `json:"id"`
		} `json:"room"`
	}
	decodeJSONResponse(t, rec, &resp)
	if resp.Room.ID == uuid.Nil {
		t.Fatal("expected room id")
	}
	return resp.Room
}

func (e *integrationTestEnv) createSchedule(t *testing.T, token string, roomID uuid.UUID, date time.Time, startTime, endTime string) {
	t.Helper()

	body := map[string]any{
		"roomId":     roomID.String(),
		"daysOfWeek": []int32{apiDayOfWeek(date.Weekday())},
		"startTime":  startTime,
		"endTime":    endTime,
	}
	path := fmt.Sprintf("/rooms/%s/schedule/create", roomID)
	rec := e.performJSONRequest(t, stdhttp.MethodPost, path, token, body)
	if rec.Code != stdhttp.StatusCreated {
		t.Fatalf("create schedule expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
}

func (e *integrationTestEnv) listSlots(t *testing.T, token string, roomID uuid.UUID, date time.Time) []struct {
	ID uuid.UUID `json:"id"`
} {
	t.Helper()

	path := fmt.Sprintf("/rooms/%s/slots/list?date=%s", roomID, date.Format("2006-01-02"))
	rec := e.performJSONRequest(t, stdhttp.MethodGet, path, token, nil)
	if rec.Code != stdhttp.StatusOK {
		t.Fatalf("list slots expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Slots []struct {
			ID uuid.UUID `json:"id"`
		} `json:"slots"`
	}
	decodeJSONResponse(t, rec, &resp)
	return resp.Slots
}

func (e *integrationTestEnv) createBooking(t *testing.T, token string, slotID uuid.UUID) struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"userId"`
	Status string    `json:"status"`
} {
	t.Helper()

	body := map[string]any{
		"slotId": slotID.String(),
	}
	rec := e.performJSONRequest(t, stdhttp.MethodPost, "/bookings/create", token, body)
	if rec.Code != stdhttp.StatusCreated {
		t.Fatalf("create booking expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Booking struct {
			ID     uuid.UUID `json:"id"`
			UserID uuid.UUID `json:"userId"`
			Status string    `json:"status"`
		} `json:"booking"`
	}
	decodeJSONResponse(t, rec, &resp)
	return resp.Booking
}

func (e *integrationTestEnv) cancelBooking(t *testing.T, token string, bookingID uuid.UUID) struct {
	ID     uuid.UUID `json:"id"`
	Status string    `json:"status"`
} {
	t.Helper()

	path := fmt.Sprintf("/bookings/%s/cancel", bookingID)
	rec := e.performJSONRequest(t, stdhttp.MethodPost, path, token, nil)
	if rec.Code != stdhttp.StatusOK {
		t.Fatalf("cancel booking expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Booking struct {
			ID     uuid.UUID `json:"id"`
			Status string    `json:"status"`
		} `json:"booking"`
	}
	decodeJSONResponse(t, rec, &resp)
	return resp.Booking
}

func (e *integrationTestEnv) performJSONRequest(t *testing.T, method, path, token string, body any) *httptest.ResponseRecorder {
	t.Helper()

	var reqBody []byte
	var err error
	if body != nil {
		reqBody, err = json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal request body failed: %v", err)
		}
	}

	req := httptest.NewRequest(method, path, bytes.NewReader(reqBody))
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)
	return rec
}

func decodeJSONResponse(t *testing.T, rec *httptest.ResponseRecorder, target any) {
	t.Helper()
	if err := json.Unmarshal(rec.Body.Bytes(), target); err != nil {
		t.Fatalf("decode response failed: %v; body=%s", err, rec.Body.String())
	}
}

func apiDayOfWeek(weekday time.Weekday) int32 {
	if weekday == time.Sunday {
		return 7
	}
	return int32(weekday)
}
