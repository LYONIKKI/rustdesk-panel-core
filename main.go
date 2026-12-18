package main

import (
	"log"
	"os"
	"rustdesk_panel/src/config"
	"rustdesk_panel/src/controllers"
	"rustdesk_panel/src/services"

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

	notificador := services.NewNotificador(appState.DB)

	authCtrl := controllers.NewAuthController(appState.DB)
	equiposCtrl := controllers.NewEquiposController(appState.DB)
	escuchaCtrl := controllers.NewEscuchaController(
		appState.DB,
		getEnv("RUSTDESK_DB_PATH", "/home/user/rustdesk-server/data/db_v2.sqlite3"),
	)
	adminSoporteCtrl := controllers.NewAdminSoporteController(appState.DB)
	soporteCtrl := controllers.NewSoporteController(appState.DB, notificador)
	inventarioSoporteCtrl := controllers.NewInventarioSoporteController(appState.DB)
	otrosEquiposCtrl := controllers.NewOtrosEquiposController(appState.DB)
	// Portal público principal (pantalla dividida: usuario + login soporte)
	app.Get("/", soporteCtrl.VistaPortalPublico)
	app.Get("/solicitar-soporte", soporteCtrl.VistaSolicitarSoporte)
	app.Get("/api/public/categorias", soporteCtrl.ListarCategoriasPublicas)
	app.Post("/api/public/tickets", soporteCtrl.CrearTicket)
	app.Get("/api/public/tickets/consultar/:codigo", soporteCtrl.ConsultarTicketPublico)

	// Rutas públicas de autenticación
	app.Get("/login", func(c *fiber.Ctx) error {
		return c.Redirect("/", fiber.StatusFound)
	})
	app.Post("/api/login", authCtrl.Login)
	app.Get("/logout", authCtrl.Logout)

	// Rutas protegidas por sesión
	protected := app.Group("/", authCtrl.MiddlewareRequerirLogin)
	protected.Get("/equipos", equiposCtrl.VistaEquipos)
	protected.Get("/escucha", escuchaCtrl.VistaEscucha)
	protected.Get("/soporte", soporteCtrl.VistaSoporte)
	protected.Get("/soporte/seguimiento", soporteCtrl.VistaSeguimiento)
	protected.Get("/otros-equipos", otrosEquiposCtrl.VistaOtrosEquipos)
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

	// API de soporte y seguimiento
	soporteAPI := api.Group("/soporte")
	soporteAPI.Get("/categorias", adminSoporteCtrl.ListarCategorias)
	soporteAPI.Get("/tickets", soporteCtrl.ListarTickets)
	soporteAPI.Post("/tickets", soporteCtrl.CrearTicket)
	soporteAPI.Put("/tickets/:id/estado", soporteCtrl.ActualizarEstadoTicket)
	soporteAPI.Get("/tickets/:id/historial", soporteCtrl.HistorialTicket)
	soporteAPI.Post("/probar-envio", soporteCtrl.ProbarEnvio)
	soporteAPI.Get("/equipos-autocompletar", inventarioSoporteCtrl.AutocompletarEquipos)
	soporteAPI.Put("/tickets/:id/diagnostico", inventarioSoporteCtrl.GuardarDiagnosticoEquipo)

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

	api.Get("/otros-equipos", otrosEquiposCtrl.ListarOtrosEquipos)
	api.Post("/otros-equipos", otrosEquiposCtrl.CrearOtroEquipo)
	api.Put("/otros-equipos/:id", otrosEquiposCtrl.EditarOtroEquipo)
	api.Delete("/otros-equipos/:id", authCtrl.MiddlewareRol("SUPERADMIN", "ADMIN"), otrosEquiposCtrl.EliminarOtroEquipo)

	port := getEnv("PORT", "3011")
	log.Printf("🚀 Servidor RustDesk Panel corriendo en el puerto %s...", port)
	log.Fatal(app.Listen(":" + port))
}
