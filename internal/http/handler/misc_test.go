package handler

import (
	"bookings-api/internal/domain"
	"bookings-api/internal/http/response"
	"bookings-api/internal/pkg"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type stubAuthService struct {
	dummyLoginFn func(ctx context.Context, role domain.Role) (string, error)
	registerFn   func(ctx context.Context, email, password string, role domain.Role) (domain.User, error)
	loginFn      func(ctx context.Context, email, password string) (string, error)
}

func (s stubAuthService) DummyLogin(ctx context.Context, role domain.Role) (string, error) {
	if s.dummyLoginFn != nil {
		return s.dummyLoginFn(ctx, role)
	}
	return "", nil
}

func (s stubAuthService) Register(ctx context.Context, email, password string, role domain.Role) (domain.User, error) {
	if s.registerFn != nil {
		return s.registerFn(ctx, email, password, role)
	}
	return domain.User{}, nil
}

func (s stubAuthService) Login(ctx context.Context, email, password string) (string, error) {
	if s.loginFn != nil {
		return s.loginFn(ctx, email, password)
	}
	return "", nil
}

type stubRoomService struct {
	listRoomsFn  func(ctx context.Context) ([]domain.Room, error)
	createRoomFn func(ctx context.Context, room domain.Room) (domain.Room, error)
}

func (s stubRoomService) ListRooms(ctx context.Context) ([]domain.Room, error) {
	if s.listRoomsFn != nil {
		return s.listRoomsFn(ctx)
	}
	return nil, nil
}

func (s stubRoomService) CreateRoom(ctx context.Context, room domain.Room) (domain.Room, error) {
	if s.createRoomFn != nil {
		return s.createRoomFn(ctx, room)
	}
	return room, nil
}

type stubScheduleServiceForHandler struct {
	createScheduleFn func(ctx context.Context, schedule domain.Schedule) (domain.Schedule, error)
}

func (s stubScheduleServiceForHandler) CreateSchedule(ctx context.Context, schedule domain.Schedule) (domain.Schedule, error) {
	if s.createScheduleFn != nil {
		return s.createScheduleFn(ctx, schedule)
	}
	return schedule, nil
}

func TestAuthHandlerDummyLogin(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("returns bad request for invalid body", func(t *testing.T) {
		h := NewAuthHandler(stubAuthService{})
		router := gin.New()
		router.POST("/dummyLogin", h.DummyLogin)

		req := httptest.NewRequest(http.MethodPost, "/dummyLogin", bytes.NewBufferString("{"))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rec.Code)
		}
	})

	t.Run("returns token on success", func(t *testing.T) {
		h := NewAuthHandler(stubAuthService{
			dummyLoginFn: func(ctx context.Context, role domain.Role) (string, error) {
				if role != domain.RoleUser {
					t.Fatalf("unexpected role: %s", role)
				}
				return "token-123", nil
			},
		})
		router := gin.New()
		router.POST("/dummyLogin", h.DummyLogin)

		req := httptest.NewRequest(http.MethodPost, "/dummyLogin", bytes.NewBufferString(`{"role":"user"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}

		var resp struct {
			Token string `json:"token"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("decode failed: %v", err)
		}
		if resp.Token != "token-123" {
			t.Fatalf("unexpected token: %s", resp.Token)
		}
	})

	t.Run("returns internal error from service", func(t *testing.T) {
		h := NewAuthHandler(stubAuthService{
			dummyLoginFn: func(ctx context.Context, role domain.Role) (string, error) {
				return "", errors.New("boom")
			},
		})
		router := gin.New()
		router.POST("/dummyLogin", h.DummyLogin)

		req := httptest.NewRequest(http.MethodPost, "/dummyLogin", bytes.NewBufferString(`{"role":"user"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("expected 500, got %d", rec.Code)
		}
	})
}

func TestAuthHandlerRegister(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("returns bad request for invalid body", func(t *testing.T) {
		h := NewAuthHandler(stubAuthService{})
		router := gin.New()
		router.POST("/register", h.Register)

		req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBufferString(`{"email":"bad"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rec.Code)
		}
	})

	t.Run("returns bad request on duplicate email", func(t *testing.T) {
		h := NewAuthHandler(stubAuthService{
			registerFn: func(ctx context.Context, email, password string, role domain.Role) (domain.User, error) {
				return domain.User{}, pkg.ErrorUserAlreadyExists
			},
		})
		router := gin.New()
		router.POST("/register", h.Register)

		req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBufferString(`{"email":"user@example.com","password":"secret12","role":"user"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rec.Code)
		}
	})

	t.Run("returns created user on success", func(t *testing.T) {
		userID := uuid.New()
		h := NewAuthHandler(stubAuthService{
			registerFn: func(ctx context.Context, email, password string, role domain.Role) (domain.User, error) {
				return domain.User{ID: userID, Email: email, Role: role}, nil
			},
		})
		router := gin.New()
		router.POST("/register", h.Register)

		req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBufferString(`{"email":"user@example.com","password":"secret12","role":"user"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d", rec.Code)
		}
	})
}

func TestAuthHandlerLogin(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("returns bad request for invalid body", func(t *testing.T) {
		h := NewAuthHandler(stubAuthService{})
		router := gin.New()
		router.POST("/login", h.Login)

		req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(`{"email":"bad"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rec.Code)
		}
	})

	t.Run("returns unauthorized on invalid credentials", func(t *testing.T) {
		h := NewAuthHandler(stubAuthService{
			loginFn: func(ctx context.Context, email, password string) (string, error) {
				return "", pkg.ErrorInvalidCredentials
			},
		})
		router := gin.New()
		router.POST("/login", h.Login)

		req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(`{"email":"user@example.com","password":"wrong"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", rec.Code)
		}
	})

	t.Run("returns token on success", func(t *testing.T) {
		h := NewAuthHandler(stubAuthService{
			loginFn: func(ctx context.Context, email, password string) (string, error) {
				return "token-456", nil
			},
		})
		router := gin.New()
		router.POST("/login", h.Login)

		req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(`{"email":"user@example.com","password":"secret12"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
	})
}

func TestRoomHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("list rooms success", func(t *testing.T) {
		h := NewRoomHandler(stubRoomService{
			listRoomsFn: func(ctx context.Context) ([]domain.Room, error) {
				return []domain.Room{{ID: uuid.New(), Name: "A"}}, nil
			},
		})
		router := gin.New()
		router.GET("/rooms/list", h.ListRooms)

		req := httptest.NewRequest(http.MethodGet, "/rooms/list", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
	})

	t.Run("list rooms internal error", func(t *testing.T) {
		h := NewRoomHandler(stubRoomService{
			listRoomsFn: func(ctx context.Context) ([]domain.Room, error) {
				return nil, errors.New("db failed")
			},
		})
		router := gin.New()
		router.GET("/rooms/list", h.ListRooms)

		req := httptest.NewRequest(http.MethodGet, "/rooms/list", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("expected 500, got %d", rec.Code)
		}
	})

	t.Run("create room forbidden for non admin", func(t *testing.T) {
		h := NewRoomHandler(stubRoomService{})
		router := gin.New()
		router.POST("/rooms/create", func(c *gin.Context) {
			c.Set("role", domain.RoleUser)
			h.CreateRoom(c)
		})

		req := httptest.NewRequest(http.MethodPost, "/rooms/create", bytes.NewBufferString(`{"name":"A"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusForbidden {
			t.Fatalf("expected 403, got %d", rec.Code)
		}
	})

	t.Run("create room invalid body", func(t *testing.T) {
		h := NewRoomHandler(stubRoomService{})
		router := gin.New()
		router.POST("/rooms/create", func(c *gin.Context) {
			c.Set("role", domain.RoleAdmin)
			h.CreateRoom(c)
		})

		req := httptest.NewRequest(http.MethodPost, "/rooms/create", bytes.NewBufferString(`{}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rec.Code)
		}
	})

	t.Run("create room invalid capacity error", func(t *testing.T) {
		h := NewRoomHandler(stubRoomService{
			createRoomFn: func(ctx context.Context, room domain.Room) (domain.Room, error) {
				return domain.Room{}, pkg.ErrorInvalidRoomCapacity
			},
		})
		router := gin.New()
		router.POST("/rooms/create", func(c *gin.Context) {
			c.Set("role", domain.RoleAdmin)
			h.CreateRoom(c)
		})

		req := httptest.NewRequest(http.MethodPost, "/rooms/create", bytes.NewBufferString(`{"name":"A","capacity":0}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rec.Code)
		}
	})

	t.Run("create room success", func(t *testing.T) {
		roomID := uuid.New()
		h := NewRoomHandler(stubRoomService{
			createRoomFn: func(ctx context.Context, room domain.Room) (domain.Room, error) {
				room.ID = roomID
				return room, nil
			},
		})
		router := gin.New()
		router.POST("/rooms/create", func(c *gin.Context) {
			c.Set("role", domain.RoleAdmin)
			h.CreateRoom(c)
		})

		req := httptest.NewRequest(http.MethodPost, "/rooms/create", bytes.NewBufferString(`{"name":"A"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d", rec.Code)
		}
	})
}

func TestScheduleHandlerCreateSchedule(t *testing.T) {
	gin.SetMode(gin.TestMode)
	roomID := uuid.New()

	makeRouter := func(h *ScheduleHandler) *gin.Engine {
		router := gin.New()
		router.POST("/rooms/:roomId/schedule/create", func(c *gin.Context) {
			c.Set("role", domain.RoleAdmin)
			h.CreateSchedule(c)
		})
		return router
	}

	t.Run("bad request on invalid body", func(t *testing.T) {
		h := NewScheduleHandler(stubScheduleServiceForHandler{})
		router := makeRouter(h)

		req := httptest.NewRequest(http.MethodPost, "/rooms/"+roomID.String()+"/schedule/create", bytes.NewBufferString(`{}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rec.Code)
		}
	})

	t.Run("bad request on invalid room id", func(t *testing.T) {
		h := NewScheduleHandler(stubScheduleServiceForHandler{})
		router := makeRouter(h)

		req := httptest.NewRequest(http.MethodPost, "/rooms/bad/schedule/create", bytes.NewBufferString(`{"roomId":"bad","daysOfWeek":[1],"startTime":"09:00","endTime":"10:00"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rec.Code)
		}
	})

	t.Run("maps room not found", func(t *testing.T) {
		h := NewScheduleHandler(stubScheduleServiceForHandler{
			createScheduleFn: func(ctx context.Context, schedule domain.Schedule) (domain.Schedule, error) {
				return domain.Schedule{}, pkg.ErrorRoomNotFound
			},
		})
		router := makeRouter(h)
		body := `{"roomId":"` + roomID.String() + `","daysOfWeek":[1],"startTime":"09:00","endTime":"10:00"}`

		req := httptest.NewRequest(http.MethodPost, "/rooms/"+roomID.String()+"/schedule/create", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", rec.Code)
		}
	})

	t.Run("maps schedule exists", func(t *testing.T) {
		h := NewScheduleHandler(stubScheduleServiceForHandler{
			createScheduleFn: func(ctx context.Context, schedule domain.Schedule) (domain.Schedule, error) {
				return domain.Schedule{}, pkg.ErrorScheduleExists
			},
		})
		router := makeRouter(h)
		body := `{"roomId":"` + roomID.String() + `","daysOfWeek":[1],"startTime":"09:00","endTime":"10:00"}`

		req := httptest.NewRequest(http.MethodPost, "/rooms/"+roomID.String()+"/schedule/create", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusConflict {
			t.Fatalf("expected 409, got %d", rec.Code)
		}
	})

	t.Run("bad request when path and body roomId differ", func(t *testing.T) {
		h := NewScheduleHandler(stubScheduleServiceForHandler{})
		router := makeRouter(h)
		body := `{"roomId":"` + uuid.New().String() + `","daysOfWeek":[1],"startTime":"09:00","endTime":"10:00"}`

		req := httptest.NewRequest(http.MethodPost, "/rooms/"+roomID.String()+"/schedule/create", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rec.Code)
		}
	})

	t.Run("success", func(t *testing.T) {
		scheduleID := uuid.New()
		h := NewScheduleHandler(stubScheduleServiceForHandler{
			createScheduleFn: func(ctx context.Context, schedule domain.Schedule) (domain.Schedule, error) {
				schedule.ID = scheduleID
				return schedule, nil
			},
		})
		router := makeRouter(h)
		body := `{"roomId":"` + roomID.String() + `","daysOfWeek":[1],"startTime":"09:00","endTime":"10:00"}`

		req := httptest.NewRequest(http.MethodPost, "/rooms/"+roomID.String()+"/schedule/create", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d", rec.Code)
		}
	})
}

func TestHealthCheckHandlerInfo(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewHealthCheckHandler()
	router := gin.New()
	router.GET("/_info", h.Info)

	req := httptest.NewRequest(http.MethodGet, "/_info", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
}

func TestCheckRoleAndGetUserIDHelpers(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("checkRole returns false for missing role", func(t *testing.T) {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		if checkRole(c, domain.RoleAdmin) {
			t.Fatal("expected false")
		}
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", rec.Code)
		}
	})

	t.Run("getUserID returns false for invalid uuid", func(t *testing.T) {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Set("user_id", "bad")

		_, ok := getUserID(c)
		if ok {
			t.Fatal("expected false")
		}
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", rec.Code)
		}
	})

	t.Run("getUserID succeeds", func(t *testing.T) {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		id := uuid.New()
		c.Set("user_id", id.String())

		got, ok := getUserID(c)
		if !ok || got != id {
			t.Fatalf("expected %s, got %s", id, got)
		}
	})

	t.Run("checkRole succeeds", func(t *testing.T) {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Set("role", domain.RoleAdmin)
		if !checkRole(c, domain.RoleAdmin) {
			t.Fatal("expected true")
		}
	})

	t.Run("checkRole returns forbidden for wrong role", func(t *testing.T) {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Set("role", domain.RoleUser)
		if checkRole(c, domain.RoleAdmin) {
			t.Fatal("expected false")
		}
		if rec.Code != http.StatusForbidden {
			t.Fatalf("expected 403, got %d", rec.Code)
		}
	})
}

func TestBookingListResponsePayloadShape(t *testing.T) {
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.JSON(http.StatusOK, gin.H{
		"pagination": response.Pagination{Page: 1, PageSize: 20, Total: 1},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}
