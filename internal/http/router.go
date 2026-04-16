package http

import (
	_ "bookings-api/docs"
	"bookings-api/internal/app"
	"bookings-api/internal/auth"
	"bookings-api/internal/config"
	"bookings-api/internal/http/handler"
	"bookings-api/internal/http/middleware"
	"bookings-api/internal/repository/postgres"
	"bookings-api/internal/service"
	"log"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func Run() error {
	cfg, err := config.InitConfig()
	if err != nil {
		log.Fatalf("Config error: %v", err)
	}
	jwtManager := auth.NewJWTManager(cfg.JWTSecret)
	db, err := app.NewPostgresDatabase(cfg.Dsn)
	if err != nil {
		log.Fatalf("Error connecting to database: %v", err)
	}

	// repository
	authRepo := postgres.NewAuthRepository(db)
	roomRepo := postgres.NewRoomRepository(db)
	scheduleRepo := postgres.NewScheduleRepository(db)
	slotRepo := postgres.NewSlotRepository(db)
	bookingRepo := postgres.NewBookingRepository(db)
	transactor := postgres.NewTransactor(db)

	// service
	authService := service.NewAuthSerice(authRepo, jwtManager)
	roomService := service.NewRoomService(roomRepo)
	scheduleService := service.NewScheduleService(scheduleRepo, roomRepo, slotRepo, transactor)
	slotService := service.NewSlotService(slotRepo, roomRepo, scheduleRepo)
	bookingService := service.NewBookingService(bookingRepo)
	//handler
	healthcheckHander := handler.NewHealthCheckHandler()
	authHandler := handler.NewAuthHandler(authService)
	roomHandler := handler.NewRoomHandler(roomService)
	scheduleHandler := handler.NewScheduleHandler(scheduleService)
	slotHandler := handler.NewSlotHandler(slotService)
	bookingHandler := handler.NewBookingHandler(bookingService)
	//router
	r := gin.Default()

	r.Any("/_info", healthcheckHander.Info)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	r.POST("/register", authHandler.Register)
	r.POST("/login", authHandler.Login)
	r.POST("/dummyLogin", authHandler.DummyLogin)

	authorized := r.Group("/rooms", middleware.AuthMiddleWare(jwtManager))
	{
		authorized.GET("/list", roomHandler.ListRooms)
		authorized.POST("/create", roomHandler.CreateRoom)
		authorized.POST("/:roomId/schedule/create", scheduleHandler.CreateSchedule)
		authorized.GET("/:roomId/slots/list", slotHandler.GetSlots)
	}

	authorized = r.Group("/bookings", middleware.AuthMiddleWare(jwtManager))
	{
		authorized.POST("/create", bookingHandler.CreateBooking)
		authorized.GET("/my", bookingHandler.GetUserBookings)
		authorized.POST("/:bookingId/cancel", bookingHandler.CancelBooking)
		authorized.GET("/list", bookingHandler.ListBookings)
	}
	return r.Run()
}
