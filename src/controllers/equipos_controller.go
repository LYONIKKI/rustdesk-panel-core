package controllers

import (
	"database/sql"
	"rustdesk_panel/src/models"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type EquiposController struct {
	DB *sql.DB
}

func NewEquiposController(db *sql.DB) *EquiposController {
	return &EquiposController{DB: db}
}

func (ec *EquiposController) VistaEquipos(c *fiber.Ctx) error {
	rol, _ := c.Locals("rol").(string)
	nombre, _ := c.Locals("nombre").(string)

	rows, err := ec.DB.Query(`
		SELECT id, hostname, COALESCE(ip_address, ''), COALESCE(status, 'Activo'), COALESCE(TO_CHAR(updated_at, 'YYYY-MM-DD HH24:MI:SS'), '')
		FROM rustdesk_nodes
		ORDER BY updated_at DESC
	`)
	if err != nil {
		return c.Render("equipos", fiber.Map{
			"ActiveMenu": "equipos",
			"Nodes":      []models.Node{},
			"Rol":        rol,
			"Nombre":     nombre,
		})
	}
	defer rows.Close()

	var nodes []models.Node
	for rows.Next() {
		var n models.Node
		if err := rows.Scan(&n.ID, &n.Hostname, &n.IpAddress, &n.Status, &n.UpdatedAt); err != nil {
			continue
		}
		nodes = append(nodes, n)
	}
	if err := rows.Err(); err != nil {
		return c.Status(500).SendString("Error al leer equipos: " + err.Error())
	}

	return c.Render("equipos", fiber.Map{
		"ActiveMenu": "equipos",
		"Nodes":      nodes,
		"Rol":        rol,
		"Nombre":     nombre,
	})
}

func (ec *EquiposController) CrearEquipo(c *fiber.Ctx) error {
	var req models.Node
	if err := c.BodyParser(&req); err != nil || req.ID == "" || req.Hostname == "" {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "ID y Área/Nombre son obligatorios"})
	}

	_, err := ec.DB.Exec(`
		INSERT INTO rustdesk_nodes (id, hostname, ip_address, status, updated_at)
		VALUES ($1, $2, $3, 'Activo', CURRENT_TIMESTAMP)
	`, req.ID, req.Hostname, req.IpAddress)

	if err != nil {
		if strings.Contains(err.Error(), "23505") || strings.Contains(strings.ToLower(err.Error()), "unique") || strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			return c.Status(409).JSON(fiber.Map{
				"status":  "error",
				"message": "El ID de RustDesk '" + req.ID + "' ya está registrado.",
			})
		}
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": err.Error()})
	}

	return c.JSON(fiber.Map{"status": "ok", "message": "Equipo guardado"})
}

func (ec *EquiposController) EditarEquipo(c *fiber.Ctx) error {
	idParam := c.Params("id")
	var req models.Node
	if err := c.BodyParser(&req); err != nil || req.Hostname == "" {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Datos inválidos para editar"})
	}

	res, err := ec.DB.Exec(`
		UPDATE rustdesk_nodes
		SET hostname = $1, ip_address = $2, updated_at = CURRENT_TIMESTAMP
		WHERE id = $3
	`, req.Hostname, req.IpAddress, idParam)

	if err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": err.Error()})
	}
	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return c.Status(404).JSON(fiber.Map{"status": "error", "message": "Equipo no encontrado"})
	}

	return c.JSON(fiber.Map{"status": "ok", "message": "Equipo actualizado"})
}

func (ec *EquiposController) EliminarEquipo(c *fiber.Ctx) error {
	idParam := c.Params("id")
	res, err := ec.DB.Exec(`DELETE FROM rustdesk_nodes WHERE id = $1`, idParam)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": err.Error()})
	}
	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return c.Status(404).JSON(fiber.Map{"status": "error", "message": "Equipo no encontrado"})
	}

	return c.JSON(fiber.Map{"status": "ok", "message": "Equipo eliminado"})
}
