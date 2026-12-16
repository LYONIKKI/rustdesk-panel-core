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
	adminSoporteCtrl := controllers.NewAdminSoporteController(appState.DB)

	// Rutas públicas de autenticación
	app.Get("/login", authCtrl.VistaLogin)
	app.Post("/api/login", authCtrl.Login)
	app.Get("/logout", authCtrl.Logout)

	// Rutas protegidas por sesión
	protected := app.Group("/", authCtrl.MiddlewareRequerirLogin)
	protected.Get("/equipos", equiposCtrl.VistaEquipos)
	protected.Get("/escucha", escuchaCtrl.VistaEscucha)

	// Vistas de administración (SUPERADMIN y ADMIN)
	adminViews := protected.Group("/", authCtrl.MiddlewareRol("SUPERADMIN", "ADMIN"))
	adminViews.Get("/categorias", adminSoporteCtrl.VistaCategorias)
	adminViews.Get("/usuarios", adminSoporteCtrl.VistaUsuarios)

	// API protegida por sesión
	api := app.Group("/api", authCtrl.MiddlewareRequerirLogin)
	api.Post("/equipos", equiposCtrl.CrearEquipo)
	api.Put("/equipos/:id", equiposCtrl.EditarEquipo)
	api.Delete("/equipos/:id", authCtrl.MiddlewareRol("SUPERADMIN"), equiposCtrl.EliminarEquipo)
	api.Get("/escucha/peers", escuchaCtrl.ListarDetectados)

	// API de administración de categorías, usuarios y asignaciones
	adminAPI := api.Group("/admin", authCtrl.MiddlewareRol("SUPERADMIN", "ADMIN"))
	adminAPI.Get("/categorias", adminSoporteCtrl.ListarCategorias)
	adminAPI.Post("/categorias", adminSoporteCtrl.CrearCategoria)
	adminAPI.Put("/categorias/:id", adminSoporteCtrl.EditarCategoria)
	adminAPI.Delete("/categorias/:id", adminSoporteCtrl.EliminarCategoria)

	adminAPI.Get("/usuarios", adminSoporteCtrl.ListarUsuarios)
	adminAPI.Post("/usuarios", adminSoporteCtrl.CrearUsuario)
	adminAPI.Put("/usuarios/:id", adminSoporteCtrl.EditarUsuario)
	adminAPI.Delete("/usuarios/:id", adminSoporteCtrl.EliminarUsuario)
	adminAPI.Put("/usuarios/:id/asignaciones", adminSoporteCtrl.GuardarAsignacionesUsuario)

	port := getEnv("PORT", "3011")
	log.Printf("🚀 Servidor RustDesk Panel corriendo en el puerto %s...", port)
	log.Fatal(app.Listen(":" + port))
}
