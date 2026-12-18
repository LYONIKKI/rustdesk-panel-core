package controllers

import (
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/session"
	"golang.org/x/crypto/bcrypt"
)

type AuthController struct {
	DB    *sql.DB
	Store *session.Store
}

func NewAuthController(db *sql.DB) *AuthController {
	store := session.New(session.Config{
		KeyLookup:      "cookie:rustdesk_sid",
		Expiration:     24 * time.Hour * 7,
		CookieHTTPOnly: true,
		CookieSameSite: "Lax",
	})
	return &AuthController{
		DB:    db,
		Store: store,
	}
}

func hashSHA256(plain string) string {
	sum := sha256.Sum256([]byte(plain))
	return hex.EncodeToString(sum[:])
}

func (ac *AuthController) MiddlewareRequerirLogin(c *fiber.Ctx) error {
	sess, err := ac.Store.Get(c)
	if err != nil {
		if strings.HasPrefix(c.Path(), "/api/") {
			return c.Status(401).JSON(fiber.Map{"status": "error", "message": "No autenticado"})
		}
		return c.Redirect("/login")
	}

	user, ok := sess.Get("usuario").(string)
	if !ok || user == "" {
		if strings.HasPrefix(c.Path(), "/api/") {
			return c.Status(401).JSON(fiber.Map{"status": "error", "message": "Sesión expirada"})
		}
		return c.Redirect("/login")
	}

	userID, _ := sess.Get("user_id").(int)
	nombre, _ := sess.Get("nombre").(string)
	rol, _ := sess.Get("rol").(string)
	if strings.TrimSpace(rol) == "" {
		rol = "SOPORTE"
	}
	rol = strings.ToUpper(strings.TrimSpace(rol))

	c.Locals("user_id", userID)
	c.Locals("usuario", user)
	c.Locals("nombre", nombre)
	c.Locals("rol", rol)

	return c.Next()
}

// MiddlewareRol restringe el acceso a los roles indicados (ej. "SUPERADMIN", "ADMIN")
func (ac *AuthController) MiddlewareRol(rolesPermitidos ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		rolActual, _ := c.Locals("rol").(string)
		for _, r := range rolesPermitidos {
			if strings.EqualFold(rolActual, r) {
				return c.Next()
			}
		}

		if strings.HasPrefix(c.Path(), "/api/") {
			return c.Status(403).JSON(fiber.Map{
				"status":  "error",
				"message": "Acceso denegado: acción permitida solo para roles autorizados",
			})
		}
		return c.Status(403).Redirect("/equipos")
	}
}

func (ac *AuthController) VistaLogin(c *fiber.Ctx) error {
	sess, err := ac.Store.Get(c)
	if err == nil {
		if user, ok := sess.Get("usuario").(string); ok && user != "" {
			return c.Redirect("/equipos")
		}
	}
	return c.Render("login", fiber.Map{})
}

func (ac *AuthController) Login(c *fiber.Ctx) error {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.BodyParser(&req); err != nil || strings.TrimSpace(req.Username) == "" || req.Password == "" {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Ingrese usuario y contraseña"})
	}

	var userID int
	var storedHash, nombre, rol string
	var activo bool
	err := ac.DB.QueryRow(`
		SELECT id, password_hash, nombre_completo, COALESCE(rol, 'SOPORTE'), activo
		FROM rustdesk_users
		WHERE LOWER(username) = LOWER($1)
	`, strings.TrimSpace(req.Username)).Scan(&userID, &storedHash, &nombre, &rol, &activo)

	if err != nil || !activo {
		return c.Status(401).JSON(fiber.Map{"status": "error", "message": "Credenciales incorrectas"})
	}

	storedTrim := strings.TrimSpace(storedHash)
	passwordOK := false

	if strings.HasPrefix(storedTrim, "$2a$") || strings.HasPrefix(storedTrim, "$2b$") || strings.HasPrefix(storedTrim, "$2y$") {
		passwordOK = bcrypt.CompareHashAndPassword([]byte(storedTrim), []byte(req.Password)) == nil
	} else {
		inputHash := hashSHA256(req.Password)
		a := []byte(strings.ToLower(storedTrim))
		b := []byte(strings.ToLower(inputHash))
		passwordOK = len(a) == len(b) && subtle.ConstantTimeCompare(a, b) == 1
	}

	if !passwordOK {
		return c.Status(401).JSON(fiber.Map{"status": "error", "message": "Credenciales incorrectas"})
	}

	rolLimpio := strings.ToUpper(strings.TrimSpace(rol))
	if rolLimpio == "" {
		rolLimpio = "SOPORTE"
	}

	sess, err := ac.Store.Get(c)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Error creando sesión"})
	}
	sess.Set("user_id", userID)
	sess.Set("usuario", strings.TrimSpace(req.Username))
	sess.Set("nombre", nombre)
	sess.Set("rol", rolLimpio)
	if err := sess.Save(); err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Error guardando sesión"})
	}

	return c.JSON(fiber.Map{
		"status":   "ok",
		"message":  "Bienvenido, " + nombre,
		"redirect": "/equipos",
	})
}

func (ac *AuthController) Logout(c *fiber.Ctx) error {
	sess, err := ac.Store.Get(c)
	if err == nil {
		_ = sess.Destroy()
	}
	return c.Redirect("/login")
}
