package controllers

import (
	"database/sql"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type OtrosEquiposController struct {
	DB *sql.DB
}

func NewOtrosEquiposController(db *sql.DB) *OtrosEquiposController {
	return &OtrosEquiposController{DB: db}
}

type OtroEquipoDTO struct {
	ID           int    `json:"id"`
	TipoEquipo   string `json:"tipo_equipo"`
	NombreEquipo string `json:"nombre_equipo"`
	AreaServicio string `json:"area_servicio"`
	MarcaModelo  string `json:"marca_modelo"`
	SerieCodigo  string `json:"serie_codigo"`
	IPAddress    string `json:"ip_address"`
	Estado       string `json:"estado"`
	Observacion  string `json:"observacion"`
	UpdatedAt    string `json:"updated_at"`
}

func (oec *OtrosEquiposController) VistaOtrosEquipos(c *fiber.Ctx) error {
	rol, _ := c.Locals("rol").(string)
	nombre, _ := c.Locals("nombre").(string)

	return c.Render("otros_equipos", fiber.Map{
		"ActiveMenu": "otros_equipos",
		"Rol":        rol,
		"Nombre":     nombre,
	})
}

func (oec *OtrosEquiposController) ListarOtrosEquipos(c *fiber.Ctx) error {
	rows, err := oec.DB.Query(`
		SELECT id,
		       COALESCE(tipo_equipo, 'IMPRESORA'),
		       nombre_equipo,
		       COALESCE(area_servicio, ''),
		       COALESCE(marca_modelo, ''),
		       COALESCE(serie_codigo, ''),
		       COALESCE(ip_address, ''),
		       COALESCE(estado, 'OPERATIVO'),
		       COALESCE(observacion, ''),
		       COALESCE(TO_CHAR(updated_at, 'YYYY-MM-DD HH24:MI'), '')
		FROM public.otros_equipos
		ORDER BY id DESC
	`)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": err.Error()})
	}
	defer rows.Close()

	var items []OtroEquipoDTO
	for rows.Next() {
		var it OtroEquipoDTO
		if err := rows.Scan(
			&it.ID, &it.TipoEquipo, &it.NombreEquipo, &it.AreaServicio,
			&it.MarcaModelo, &it.SerieCodigo, &it.IPAddress, &it.Estado,
			&it.Observacion, &it.UpdatedAt,
		); err == nil {
			items = append(items, it)
		}
	}

	return c.JSON(fiber.Map{"status": "ok", "equipos": items})
}

func (oec *OtrosEquiposController) CrearOtroEquipo(c *fiber.Ctx) error {
	var req OtroEquipoDTO
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Datos inválidos"})
	}

	req.TipoEquipo = strings.ToUpper(strings.TrimSpace(req.TipoEquipo))
	if req.TipoEquipo == "" {
		req.TipoEquipo = "IMPRESORA"
	}
	req.NombreEquipo = strings.TrimSpace(req.NombreEquipo)
	req.AreaServicio = strings.TrimSpace(req.AreaServicio)
	req.MarcaModelo = strings.TrimSpace(req.MarcaModelo)
	req.SerieCodigo = strings.TrimSpace(req.SerieCodigo)
	req.IPAddress = strings.TrimSpace(req.IPAddress)
	req.Estado = strings.ToUpper(strings.TrimSpace(req.Estado))
	if req.Estado == "" {
		req.Estado = "OPERATIVO"
	}
	req.Observacion = strings.TrimSpace(req.Observacion)

	if req.NombreEquipo == "" {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "El nombre del equipo es obligatorio"})
	}

	var id int
	err := oec.DB.QueryRow(`
		INSERT INTO public.otros_equipos (
			tipo_equipo, nombre_equipo, area_servicio, marca_modelo,
			serie_codigo, ip_address, estado, observacion, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, CURRENT_TIMESTAMP)
		RETURNING id
	`, req.TipoEquipo, req.NombreEquipo, req.AreaServicio, req.MarcaModelo,
		req.SerieCodigo, req.IPAddress, req.Estado, req.Observacion,
	).Scan(&id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": err.Error()})
	}

	return c.JSON(fiber.Map{"status": "ok", "message": "Equipo registrado", "id": id})
}

func (oec *OtrosEquiposController) EditarOtroEquipo(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil || id <= 0 {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "ID inválido"})
	}

	var req OtroEquipoDTO
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Datos inválidos"})
	}

	req.TipoEquipo = strings.ToUpper(strings.TrimSpace(req.TipoEquipo))
	if req.TipoEquipo == "" {
		req.TipoEquipo = "IMPRESORA"
	}
	req.NombreEquipo = strings.TrimSpace(req.NombreEquipo)
	if req.NombreEquipo == "" {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "El nombre del equipo es obligatorio"})
	}
	req.Estado = strings.ToUpper(strings.TrimSpace(req.Estado))
	if req.Estado == "" {
		req.Estado = "OPERATIVO"
	}

	res, err := oec.DB.Exec(`
		UPDATE public.otros_equipos
		SET tipo_equipo = $1,
		    nombre_equipo = $2,
		    area_servicio = $3,
		    marca_modelo = $4,
		    serie_codigo = $5,
		    ip_address = $6,
		    estado = $7,
		    observacion = $8,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $9
	`, req.TipoEquipo, req.NombreEquipo, strings.TrimSpace(req.AreaServicio),
		strings.TrimSpace(req.MarcaModelo), strings.TrimSpace(req.SerieCodigo),
		strings.TrimSpace(req.IPAddress), req.Estado, strings.TrimSpace(req.Observacion), id,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": err.Error()})
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return c.Status(404).JSON(fiber.Map{"status": "error", "message": "Equipo no encontrado"})
	}

	return c.JSON(fiber.Map{"status": "ok", "message": "Equipo actualizado"})
}

func (oec *OtrosEquiposController) EliminarOtroEquipo(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil || id <= 0 {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "ID inválido"})
	}

	res, err := oec.DB.Exec(`DELETE FROM public.otros_equipos WHERE id = $1`, id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": err.Error()})
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return c.Status(404).JSON(fiber.Map{"status": "error", "message": "Equipo no encontrado"})
	}

	return c.JSON(fiber.Map{"status": "ok", "message": "Equipo eliminado"})
}
