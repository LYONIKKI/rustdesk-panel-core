package controllers

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type InventarioSoporteController struct {
	DB *sql.DB
}

func NewInventarioSoporteController(db *sql.DB) *InventarioSoporteController {
	return &InventarioSoporteController{DB: db}
}

func (ic *InventarioSoporteController) AutocompletarEquipos(c *fiber.Ctx) error {
	q := strings.TrimSpace(c.Query("q"))
	palabras := strings.Fields(q)

	// Subconsulta unificada: PCs (rustdesk_nodes) + Otros Equipos (otros_equipos)
	query := `
		SELECT id_texto, nombre_equipo, ip_address, origen, detalle_extra
		FROM (
			SELECT id::text AS id_texto,
			       hostname AS nombre_equipo,
			       COALESCE(ip_address, '') AS ip_address,
			       'PC' AS origen,
			       COALESCE(status, 'Activo') AS detalle_extra
			FROM public.rustdesk_nodes
			UNION ALL
			SELECT COALESCE(NULLIF(serie_codigo, ''), 'OTR-' || id::text) AS id_texto,
			       nombre_equipo || CASE WHEN COALESCE(area_servicio, '') <> '' THEN ' · ' || area_servicio ELSE '' END AS nombre_equipo,
			       COALESCE(ip_address, '') AS ip_address,
			       tipo_equipo AS origen,
			       COALESCE(marca_modelo, '') AS detalle_extra
			FROM public.otros_equipos
		) eq
		WHERE 1=1
	`
	var args []any
	argIdx := 1

	for _, palabra := range palabras {
		query += fmt.Sprintf(` AND (id_texto ILIKE $%d OR nombre_equipo ILIKE $%d OR ip_address ILIKE $%d OR origen ILIKE $%d OR detalle_extra ILIKE $%d)`, argIdx, argIdx, argIdx, argIdx, argIdx)
		args = append(args, "%"+palabra+"%")
		argIdx++
	}

	query += ` ORDER BY nombre_equipo ASC LIMIT 30`

	rows, err := ic.DB.Query(query, args...)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": err.Error()})
	}
	defer rows.Close()

	type ItemEquipo struct {
		ID           string `json:"id"`
		Hostname     string `json:"hostname"`
		IPAddress    string `json:"ip_address"`
		Origen       string `json:"origen"`
		DetalleExtra string `json:"detalle_extra"`
		Etiqueta     string `json:"etiqueta"`
	}

	var items []ItemEquipo
	for rows.Next() {
		var it ItemEquipo
		if err := rows.Scan(&it.ID, &it.Hostname, &it.IPAddress, &it.Origen, &it.DetalleExtra); err == nil {
			it.Etiqueta = "[" + it.Origen + "] " + it.Hostname + " · ID: " + it.ID
			items = append(items, it)
		}
	}

	return c.JSON(fiber.Map{
		"status":  "ok",
		"equipos": items,
	})
}

type GuardarDiagnosticoEquipoRequest struct {
	EquipoID             string `json:"equipo_id"`
	EquipoReferencia     string `json:"equipo_referencia"`
	EstadoEquipo         string `json:"estado_equipo"`
	RecomendacionSoporte string `json:"recomendacion_soporte"`
}

func (ic *InventarioSoporteController) GuardarDiagnosticoEquipo(c *fiber.Ctx) error {
	ticketID, err := c.ParamsInt("id")
	if err != nil || ticketID <= 0 {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "ID de ticket inválido"})
	}

	var req GuardarDiagnosticoEquipoRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Datos inválidos"})
	}

	eqRef := strings.TrimSpace(req.EquipoReferencia)
	estadoEq := strings.ToUpper(strings.TrimSpace(req.EstadoEquipo))
	recSoporte := strings.TrimSpace(req.RecomendacionSoporte)

	var eqIDNull sql.NullInt64
	if strings.TrimSpace(req.EquipoID) != "" {
		// Si rustdesk_nodes.id es texto (ID RustDesk) y soporte_tickets.equipo_id es INTEGER,
		// guardamos la etiqueta completa en equipo_referencia y dejamos equipo_id NULL o numérico si aplica.
		if eqRef == "" {
			eqRef = "ID RustDesk: " + strings.TrimSpace(req.EquipoID)
		}
	}

	_, err = ic.DB.Exec(`
		UPDATE public.soporte_tickets
		SET equipo_id = $1,
		    equipo_referencia = $2::text,
		    estado_equipo = $3::text,
		    recomendacion_soporte = $4::text
		WHERE id = $5
	`, eqIDNull, eqRef, estadoEq, recSoporte, ticketID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": err.Error()})
	}

	return c.JSON(fiber.Map{
		"status":  "ok",
		"message": "Equipo y diagnóstico de soporte guardados",
	})
}
