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

	c.Locals("usuario", user)
	return c.Next()
}

func (ac *AuthController) VistaLogin(c *fiber.Ctx) error {
	sess, err := ac.Store.Get(c)
	if err == nil {
		if user, ok := sess.Get("usuario").(string); ok && user != "" {
			return c.Redirect("/")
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

	var storedHash, nombre string
	var activo bool
	err := ac.DB.QueryRow(`
		SELECT password_hash, nombre_completo, activo
		FROM rustdesk_users
		WHERE LOWER(username) = LOWER($1)
	`, strings.TrimSpace(req.Username)).Scan(&storedHash, &nombre, &activo)

	if err != nil || !activo {
		return c.Status(401).JSON(fiber.Map{"status": "error", "message": "Credenciales incorrectas"})
	}

	inputHash := hashSHA256(req.Password)
	a := []byte(strings.ToLower(strings.TrimSpace(storedHash)))
	b := []byte(strings.ToLower(inputHash))
	if len(a) != len(b) || subtle.ConstantTimeCompare(a, b) != 1 {
		return c.Status(401).JSON(fiber.Map{"status": "error", "message": "Credenciales incorrectas"})
	}

	sess, err := ac.Store.Get(c)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Error creando sesión"})
	}
	sess.Set("usuario", strings.TrimSpace(req.Username))
	sess.Set("nombre", nombre)
	if err := sess.Save(); err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Error guardando sesión"})
	}

	return c.JSON(fiber.Map{
		"status":  "ok",
		"message": "Bienvenido, " + nombre,
	})
}

func (ac *AuthController) Logout(c *fiber.Ctx) error {
	sess, err := ac.Store.Get(c)
	if err == nil {
		_ = sess.Destroy()
	}
	return c.Redirect("/login")
}
