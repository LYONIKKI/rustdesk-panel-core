package main

import (
	"log"
	"os"
	"rustdesk_panel/src/config"
	"rustdesk_panel/src/controllers"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/template/html/v2"
	"github.com/joho/godotenv"
)

func getEnv(key, defaultVal string) string {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}
	return val
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️ Advertencia: No se encontró el archivo .env, usando valores por defecto")
	}

	appState := config.InitDatabases()

	engine := html.New("./public/views", ".html")
	app := fiber.New(fiber.Config{
		Views: engine,
	})

	app.Static("/public", "./public")

	authCtrl := controllers.NewAuthController(appState.DB)
	equiposCtrl := controllers.NewEquiposController(appState.DB)
	escuchaCtrl := controllers.NewEscuchaController(
		appState.DB,
		getEnv("RUSTDESK_DB_PATH", "/home/user/rustdesk-server/data/db_v2.sqlite3"),
	)

	// Rutas públicas de autenticación
	app.Get("/login", authCtrl.VistaLogin)
	app.Post("/api/login", authCtrl.Login)
	app.Get("/logout", authCtrl.Logout)

	// Rutas protegidas por sesión
	protected := app.Group("/", authCtrl.MiddlewareRequerirLogin)
	protected.Get("/", equiposCtrl.VistaEquipos)
	protected.Get("/escucha", escuchaCtrl.VistaEscucha)

	// API protegida por sesión
	api := app.Group("/api", authCtrl.MiddlewareRequerirLogin)
	api.Post("/equipos", equiposCtrl.CrearEquipo)
	api.Put("/equipos/:id", equiposCtrl.EditarEquipo)
	api.Delete("/equipos/:id", equiposCtrl.EliminarEquipo)
	api.Get("/escucha/peers", escuchaCtrl.ListarDetectados)

	port := getEnv("PORT", "3011")
	log.Printf("🚀 Servidor RustDesk Panel corriendo en el puerto %s...", port)
	log.Fatal(app.Listen(":" + port))
}
