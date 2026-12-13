package main

import (
	"fmt"
	"log"

	"ecommerce-backend/internal/config"
	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/handlers"
	"ecommerce-backend/internal/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.LoadConfig()

	// Inisialisasi Database & Seeder
	database.ConnectDB(cfg)

	r := gin.Default()

	// Konfigurasi CORS agar frontend Nuxt dapat mengakses API
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowAllOrigins = true
	corsConfig.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	corsConfig.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}
	r.Use(cors.New(corsConfig))

	// Inisialisasi Handler
	authHandler := handlers.NewAuthHandler(cfg)
	slideHandler := handlers.NewSlideHandler()
	categoryHandler := handlers.NewCategoryHandler()
	productHandler := handlers.NewProductHandler()
	cartHandler := handlers.NewCartHandler()
	transactionHandler := handlers.NewTransactionHandler()
	adminHandler := handlers.NewAdminHandler()

	// Route root / health check
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Shopee E-Commerce API Golang Gin is running!",
			"version": "1.0.0",
		})
	})

	api := r.Group("/api")
	{
		// 1. Auth Publik
		api.POST("/auth/register", authHandler.Register)
		api.POST("/auth/login", authHandler.Login)

		// 2. Banner Slide Publik
		api.GET("/slides", slideHandler.GetSlides)

		// 3. Kategori Publik
		api.GET("/categories", categoryHandler.GetCategories)

		// 4. Produk Publik
		api.GET("/products", productHandler.GetProducts)
		api.GET("/products/:id", productHandler.GetProductDetail)

		// 5. Route User Terotentikasi
		userGroup := api.Group("")
		userGroup.Use(middleware.AuthMiddleware(cfg.JWTSecret))
		{
			userGroup.GET("/auth/me", authHandler.Me)

			// Keranjang Belanja (Cart)
			userGroup.GET("/cart", cartHandler.GetCart)
			userGroup.POST("/cart", cartHandler.AddToCart)
			userGroup.PUT("/cart/:id", cartHandler.UpdateQuantity)
			userGroup.DELETE("/cart/:id", cartHandler.DeleteCartItem)

			// Checkout & Transaksi Pengguna
			userGroup.POST("/checkout", transactionHandler.Checkout)
			userGroup.GET("/orders", transactionHandler.GetUserTransactions)
			userGroup.GET("/orders/:id", transactionHandler.GetTransactionDetail)
		}

		// 6. Route Admin Panel
		adminGroup := api.Group("/admin")
		adminGroup.Use(middleware.AuthMiddleware(cfg.JWTSecret), middleware.AdminMiddleware())
		{
			// Overview Dashboard
			adminGroup.GET("/stats", adminHandler.GetDashboardStats)

			// Transaksi Admin
			adminGroup.GET("/transactions", adminHandler.GetAllTransactions)
			adminGroup.PUT("/transactions/:id/status", adminHandler.UpdateTransactionStatus)

			// User Admin
			adminGroup.GET("/users", adminHandler.GetAllUsers)

			// Master Slide
			adminGroup.GET("/slides", slideHandler.AdminGetSlides)
			adminGroup.POST("/slides", slideHandler.AdminCreateSlide)
			adminGroup.PUT("/slides/:id", slideHandler.AdminUpdateSlide)
			adminGroup.DELETE("/slides/:id", slideHandler.AdminDeleteSlide)

			// Master Kategori
			adminGroup.GET("/categories", categoryHandler.GetCategories)
			adminGroup.POST("/categories", categoryHandler.AdminCreateCategory)
			adminGroup.PUT("/categories/:id", categoryHandler.AdminUpdateCategory)
			adminGroup.DELETE("/categories/:id", categoryHandler.AdminDeleteCategory)

			// Master Product
			adminGroup.GET("/products", productHandler.GetProducts)
			adminGroup.POST("/products", productHandler.AdminCreateProduct)
			adminGroup.PUT("/products/:id", productHandler.AdminUpdateProduct)
			adminGroup.DELETE("/products/:id", productHandler.AdminDeleteProduct)
		}
	}

	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("Server backend berjalan di http://localhost%s\n", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}
}
