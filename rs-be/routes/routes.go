package routes

import (
	"database/sql"
	"os"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"

	"github.com/FpSbd/rs-be/handlers"
	"github.com/FpSbd/rs-be/repository"
)

// SetupRouter builds and returns the configured Gin engine with all routes.
func SetupRouter(db *sql.DB, mongoDB *mongo.Database) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	// Security headers middleware
	r.Use(func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Next()
	})

	// CORS middleware — only allow configured origin
	allowedOrigin := os.Getenv("CORS_ORIGIN")
	if allowedOrigin == "" {
		allowedOrigin = "http://localhost:3000"
	}
	r.Use(func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		if origin == allowedOrigin {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Content-Type,Authorization")
		}
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// --- Repositories ---
	kamarRepo := repository.NewKamarRepository(db)
	dokterRepo := repository.NewDokterRepository(db)
	obatRepo := repository.NewObatRepository(db)
	pasienRepo := repository.NewPasienRepository(db)
	pendaftaranRepo := repository.NewPendaftaranRepository(db)
	resepRepo := repository.NewResepRepository(db)
	pembayaranRepo := repository.NewPembayaranRepository(db)
	rekamMedisRepo := repository.NewRekamMedisRepository(mongoDB.Collection("rekam_medis"))

	// --- Handlers ---
	kamarH := handlers.NewKamarHandler(kamarRepo)
	dokterH := handlers.NewDokterHandler(dokterRepo)
	obatH := handlers.NewObatHandler(obatRepo)
	pasienH := handlers.NewPasienHandler(pasienRepo)
	pendaftaranH := handlers.NewPendaftaranHandler(pendaftaranRepo)
	pembayaranH := handlers.NewPembayaranHandler(pembayaranRepo)
	medicalH := handlers.NewMedicalHandler(db, rekamMedisRepo, resepRepo, pasienRepo)

	// --- Routes ---
	api := r.Group("/api")
	{
		// Health check
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "ok"})
		})

		// KAMAR
		kamar := api.Group("/kamar")
		{
			kamar.GET("", kamarH.List)
			kamar.POST("", kamarH.Create)
			kamar.GET("/:id", kamarH.GetByID)
			kamar.PUT("/:id", kamarH.Update)
			kamar.DELETE("/:id", kamarH.Delete)
		}

		// DOKTER
		dokter := api.Group("/dokter")
		{
			dokter.GET("", dokterH.List)
			dokter.POST("", dokterH.Create)
			dokter.GET("/:id", dokterH.GetByID)
			dokter.PUT("/:id", dokterH.Update)
			dokter.DELETE("/:id", dokterH.Delete)
		}

		// OBAT
		obat := api.Group("/obat")
		{
			obat.GET("", obatH.List)
			obat.POST("", obatH.Create)
			obat.GET("/:id", obatH.GetByID)
			obat.PUT("/:id", obatH.Update)
			obat.DELETE("/:id", obatH.Delete)
		}

		// PASIEN
		pasien := api.Group("/pasien")
		{
			pasien.GET("", pasienH.List)
			pasien.POST("", pasienH.Create)
			pasien.GET("/:id", pasienH.GetByID)
			pasien.PUT("/:id", pasienH.Update)
			pasien.DELETE("/:id", pasienH.Delete)
			pasien.PATCH("/:id/kamar", pasienH.AssignKamar) // inpatient room allocation
		}

		// PENDAFTARAN — Flow A
		pendaftaran := api.Group("/pendaftaran")
		{
			pendaftaran.GET("", pendaftaranH.List)
			pendaftaran.POST("", pendaftaranH.Create)
			pendaftaran.GET("/:id", pendaftaranH.GetByID)
			pendaftaran.PUT("/:id/status", pendaftaranH.UpdateStatus)
			pendaftaran.DELETE("/:id", pendaftaranH.Delete)
			pendaftaran.GET("/pasien/:id_pasien", pendaftaranH.ListByPasien)
		}

		// PEMBAYARAN
		pembayaran := api.Group("/pembayaran")
		{
			pembayaran.GET("", pembayaranH.List)
			pembayaran.GET("/:id", pembayaranH.GetByID)
			pembayaran.GET("/pasien/:id_pasien", pembayaranH.ListByPasien)
			pembayaran.PUT("/:id/bayar", pembayaranH.Settle) // kasir settle
			pembayaran.POST("/:id/rawat-inap", pembayaranH.AddBiayaKamar) // admin tagih kamar
			pembayaran.POST("/:id/tip-dokter", pembayaranH.AddTipDokter) // admin tambah tip dokter
		}

		// REKAM MEDIS (MongoDB)
		rekamMedis := api.Group("/rekam-medis")
		{
			rekamMedis.GET("/:id", medicalH.GetRekamMedis)
			rekamMedis.GET("/pasien/:id_pasien", medicalH.ListByPasien)
			rekamMedis.GET("/dokter/:id_dokter", medicalH.ListByDokter)
		}

		// RESEP
		api.GET("/resep/rekam-medis/:id", medicalH.GetResepByRekamMedis)

		// CHECKUP — Flow B orchestration
		api.POST("/checkup", medicalH.CreateCheckup)
	}

	return r
}
