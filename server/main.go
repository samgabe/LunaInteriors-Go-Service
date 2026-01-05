package main

import (
	"log"
	"os"
	"time"

	"lunainteriors-go/internal/auth"
	"lunainteriors-go/internal/config"
	"lunainteriors-go/internal/database"
	"lunainteriors-go/internal/handlers"
	"lunainteriors-go/internal/middleware"
	"lunainteriors-go/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file if present
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️  No .env file found, using system environment variables")
	}

	// Load configuration
	cfg := config.Load()
	log.Printf("🚀 Starting %s v%s", cfg.AppName, cfg.AppVersion)

	// Validate required env
	if cfg.DatabaseURL == "" || cfg.JWTSecret == "" {
		log.Fatal("❌ DATABASE_URL and JWT_SECRET are required")
	}

	// Initialize database
	db, err := database.NewDatabase(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("❌ Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Run incremental migrations
	if err := database.RunMigrations(db.DB); err != nil {
		log.Fatalf("❌ Failed to run migrations: %v", err)
	}

	// -----------------------------
	// JWT & Auth Service
	// -----------------------------
	jwtService := auth.NewJWTService(
		cfg.JWTSecret,
		time.Hour*time.Duration(cfg.JWTExpirationHours),
	)
	authService := services.NewAuthService(db.DB, jwtService)

	// -----------------------------
	// Initialize Services
	// -----------------------------
	userService := services.NewUserService(db.DB)
	projectService := services.NewProjectService(db.DB)
	taskService := services.NewTaskService(db.DB)
	notificationService := services.NewNotificationService(db.DB)
	messageService := services.NewMessageService(db.DB)
	quoteService := services.NewQuoteService(db.DB)
	invoiceService := services.NewInvoiceService(db.DB)

	// Initialize Payment Service with your keys
	// Get these from environment variables in production!
	stripeKey := os.Getenv("STRIPE_SECRET_KEY") // e.g., "sk_test_..."
	paypalClientID := os.Getenv("PAYPAL_CLIENT_ID")
	paypalSecret := os.Getenv("PAYPAL_SECRET")
	isProduction := os.Getenv("GO_ENV") == "production"

	paymentService := services.NewPaymentService(db.DB, stripeKey, paypalClientID, paypalSecret, isProduction)
	searchService := services.NewSearchService(db.DB)
	fileService := services.NewFileService(db.DB)
	//roomService := services.NewRoomService(db.DB)
	productService := services.NewProductService(db.DB)

	// -----------------------------
	// Initialize Handlers
	// -----------------------------
	authHandler := handlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userService)
	projectHandler := handlers.NewProjectHandler(projectService)
	taskHandler := handlers.NewTaskHandler(taskService)
	notificationHandler := handlers.NewNotificationHandler(notificationService)
	messageHandler := handlers.NewMessageHandler(messageService)
	quoteHandler := handlers.NewQuoteHandler(quoteService)
	invoiceHandler := handlers.NewInvoiceHandler(invoiceService)

	paymentHandler := handlers.NewPaymentHandler(paymentService)
	searchHandler := handlers.NewSearchHandler(searchService)
	fileHandler := handlers.NewFileHandler(fileService)
	//roomHandler := handlers.NewRoomHandler(roomService)
	productHandler := handlers.NewProductHandler(productService)

	// -----------------------------
	// Initialize Gin Router
	// -----------------------------
	router := gin.Default()
	router.Use(middleware.CORSMiddleware(cfg.CORSOrigins))

	// -----------------------------
	// Health Check (Public)
	// -----------------------------
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"service": cfg.AppName,
			"version": cfg.AppVersion,
		})
	})

	// -----------------------------
	// Auth Routes (Public)
	// -----------------------------
	authRoutes := router.Group("/auth")
	{
		authRoutes.POST("/register", authHandler.Register)
		authRoutes.POST("/login", authHandler.Login)
	}

	// -----------------------------
	// Protected Routes (JWT Required)
	// -----------------------------
	protected := router.Group("/")
	protected.Use(middleware.AuthMiddleware(jwtService))

	// User Routes
	userRoutes := protected.Group("/users")
	{
		userRoutes.GET("/me", userHandler.GetMe)
		userRoutes.GET("/:id", userHandler.GetUser)
		userRoutes.GET("", userHandler.GetUsers)
	}

	// Project Routes
	projectRoutes := protected.Group("/projects")
	{
		projectRoutes.GET("/:id", projectHandler.GetProject)
		projectRoutes.GET("", projectHandler.GetProjects)
		projectRoutes.POST("/", projectHandler.CreateProject)
		projectRoutes.PUT("/:id", projectHandler.UpdateProject)
	}

	// Task Routes
	taskRoutes := protected.Group("/tasks")
	{
		taskRoutes.POST("/", taskHandler.CreateTask)
		taskRoutes.GET("/", taskHandler.GetTasks) // <- add this
		taskRoutes.GET("/user/:userID", taskHandler.GetTasksByUser)
		taskRoutes.PUT("/:id", taskHandler.UpdateTask)
	}

	// Notification Routes
	notificationRoutes := protected.Group("/notifications")
	{
		notificationRoutes.POST("/", notificationHandler.CreateNotification)
		notificationRoutes.GET("/:userID", notificationHandler.GetNotifications)
		notificationRoutes.PUT("/:id/read", notificationHandler.MarkAsRead)
	}

	// Message Routes
	messageRoutes := protected.Group("/messages")
	{
		messageRoutes.POST("", messageHandler.SendMessage)
		messageRoutes.GET("/:user1/:user2", messageHandler.GetConversation)
		messageRoutes.PUT("/:id/read", messageHandler.MarkAsRead) // NEW ENDPOINT
	}

	// Quote Routes
	quoteRoutes := protected.Group("/quotes")
	{
		// Quote CRUD
		quoteRoutes.GET("", quoteHandler.GetAllQuotes)       // Get all quotes with pagination
		quoteRoutes.GET("/:id", quoteHandler.GetQuote)       // Get single quote with items
		quoteRoutes.POST("", quoteHandler.CreateQuote)       // Create new quote
		quoteRoutes.PUT("/:id", quoteHandler.UpdateQuote)    // Update quote
		quoteRoutes.DELETE("/:id", quoteHandler.DeleteQuote) // Delete quote

		// Project-specific quotes
		quoteRoutes.GET("/project/:project_id", quoteHandler.GetQuotesByProject) // Get all quotes for a project

		// Quote Items
		quoteRoutes.GET("/:id/items", quoteHandler.GetQuoteItems)               // Get all items for a quote
		quoteRoutes.POST("/:id/items", quoteHandler.AddQuoteItem)               // Add item to quote
		quoteRoutes.PUT("/:id/items/:item_id", quoteHandler.UpdateQuoteItem)    // Update quote item
		quoteRoutes.DELETE("/:id/items/:item_id", quoteHandler.DeleteQuoteItem) // Delete quote item
	}

	// Product Routes (can be public or protected based on your needs)
	productRoutes := protected.Group("/products")
	{
		productRoutes.GET("", productHandler.GetAllProducts)
		productRoutes.GET("/category/:category", productHandler.GetProductsByCategory)
		productRoutes.GET("/search", productHandler.SearchProducts)
	}

	// Invoice Routes
	invoiceRoutes := protected.Group("/invoices")
	{
		// Basic CRUD
		invoiceRoutes.GET("", invoiceHandler.GetAllInvoices)       
		invoiceRoutes.GET("/:id", invoiceHandler.GetInvoice)       
		invoiceRoutes.POST("", invoiceHandler.CreateInvoice)      
		invoiceRoutes.PUT("/:id", invoiceHandler.UpdateInvoice)    
		invoiceRoutes.DELETE("/:id", invoiceHandler.DeleteInvoice) 

		// Special operations
		invoiceRoutes.POST("/:id/pay", invoiceHandler.MarkInvoiceAsPaid)         
		invoiceRoutes.POST("/from-quote", invoiceHandler.CreateInvoiceFromQuote) 
		invoiceRoutes.GET("/stats", invoiceHandler.GetInvoiceStats)              

		// User-specific
		invoiceRoutes.GET("/user/:userID", invoiceHandler.GetInvoicesByUser) // Get by user
	}
	
	// Payment Routes
	paymentRoutes := protected.Group("/payments")
	{
		// Basic CRUD
		paymentRoutes.GET("", paymentHandler.GetAllPayments) // Get all payments
		paymentRoutes.GET("/:id", paymentHandler.GetPayment) // Get single payment
		paymentRoutes.POST("", paymentHandler.CreatePayment) // Create basic payment

		// By invoice/user
		paymentRoutes.GET("/invoice/:invoice_id", paymentHandler.GetPaymentsByInvoice) // Get payments by invoice
		paymentRoutes.GET("/user/:user_id", paymentHandler.GetPaymentsByUser)          // Get payments by user

		// Stripe endpoints
		paymentRoutes.POST("/stripe/intent", paymentHandler.CreateStripePaymentIntent) // Create Stripe payment intent
		paymentRoutes.POST("/stripe/confirm", paymentHandler.ConfirmStripePayment)     // Confirm Stripe payment

		// PayPal endpoints
		paymentRoutes.POST("/paypal/order", paymentHandler.CreatePayPalOrder)      // Create PayPal order
		paymentRoutes.POST("/paypal/capture", paymentHandler.CapturePayPalPayment) // Capture PayPal payment

		// Refunds
		paymentRoutes.POST("/:id/refund", paymentHandler.RefundPayment) // Refund a payment

		// Stats
		paymentRoutes.GET("/stats", paymentHandler.GetPaymentStats) // Get payment statistics
	}

	// Search Route
	searchRoutes := protected.Group("/search")
	{
		searchRoutes.POST("/", searchHandler.Search)
	}

	// Files Route
	fileRoutes := protected.Group("/files")
	{
		fileRoutes.POST("/upload", fileHandler.UploadFile)
	}

	// Rooms Route
	// roomRoutes := protected.Group("/rooms")
	// {
	// 	roomRoutes.POST("/", roomHandler.CreateRoom)
	// }

	// -----------------------------
	// Start Server
	// -----------------------------
	address := cfg.Host + ":" + cfg.Port
	log.Printf("🌐 Server listening on %s", address)
	log.Printf("📚 Health Check: http://%s/health", address)
	if err := router.Run(address); err != nil {
		log.Fatalf("❌ Failed to start server: %v", err)
	}
}
