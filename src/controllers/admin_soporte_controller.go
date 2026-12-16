package controllers

import (
	"database/sql"
	"rustdesk_panel/src/models"
	"strings"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

type AdminSoporteController struct {
	DB *sql.DB
}

func NewAdminSoporteController(db *sql.DB) *AdminSoporteController {
	return &AdminSoporteController{DB: db}
}

// ============================================================================
// VISTAS HTML (Opciones de Soporte + Usuarios y Asignación)
// ============================================================================

func (ac *AdminSoporteController) VistaCategorias(c *fiber.Ctx) error {
	rol, _ := c.Locals("rol").(string)
	nombre, _ := c.Locals("nombre").(string)

	return c.Render("categorias", fiber.Map{
		"ActiveMenu": "categorias",
		"Rol":        rol,
		"Nombre":     nombre,
	})
}

func (ac *AdminSoporteController) VistaUsuarios(c *fiber.Ctx) error {
	rol, _ := c.Locals("rol").(string)
	nombre, _ := c.Locals("nombre").(string)

	return c.Render("usuarios", fiber.Map{
		"ActiveMenu": "usuarios",
		"Rol":        rol,
		"Nombre":     nombre,
	})
}

// ============================================================================
// CRUD OPCIONES / SISTEMAS DE SOPORTE (soporte_categorias)
// ============================================================================

func (ac *AdminSoporteController) ListarCategorias(c *fiber.Ctx) error {
	rows, err := ac.DB.Query(`
		SELECT id,
		       COALESCE(tipo_opcion, 'SOPORTE'),
		       nombre,
		       COALESCE(descripcion, ''),
		       COALESCE(prioridad_defecto, 'MEDIA'),
		       COALESCE(activo, true)
		FROM public.soporte_categorias
		ORDER BY tipo_opcion ASC, nombre ASC
	`)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": err.Error()})
	}
	defer rows.Close()

	var items []models.CategoriaSoporte
	for rows.Next() {
		var item models.CategoriaSoporte
		if err := rows.Scan(
			&item.ID,
			&item.TipoOpcion,
			&item.Nombre,
			&item.Descripcion,
			&item.PrioridadDefecto,
			&item.Activo,
		); err == nil {
			items = append(items, item)
		}
	}

	return c.JSON(fiber.Map{
		"status":     "ok",
		"categorias": items,
	})
}

func (ac *AdminSoporteController) CrearCategoria(c *fiber.Ctx) error {
	var req models.CategoriaSoporte
	if err := c.BodyParser(&req); err != nil || strings.TrimSpace(req.Nombre) == "" {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "El nombre de la opción/sistema es obligatorio"})
	}

	tipo := strings.ToUpper(strings.TrimSpace(req.TipoOpcion))
	if tipo != "SISTEMA" && tipo != "SOPORTE" && tipo != "INSTALACION_SISTEMA" {
		tipo = "SOPORTE"
	}

	prioridad := strings.ToUpper(strings.TrimSpace(req.PrioridadDefecto))
	if prioridad != "ALTA" && prioridad != "MEDIA" && prioridad != "BAJA" {
		prioridad = "MEDIA"
	}

	var id int
	err := ac.DB.QueryRow(`
		INSERT INTO public.soporte_categorias (tipo_opcion, nombre, descripcion, prioridad_defecto, activo)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`, tipo, strings.TrimSpace(req.Nombre), strings.TrimSpace(req.Descripcion), prioridad, req.Activo).Scan(&id)

	if err != nil {
		if strings.Contains(err.Error(), "23505") {
			return c.Status(409).JSON(fiber.Map{"status": "error", "message": "Ya existe una opción con ese nombre"})
		}
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": err.Error()})
	}

	return c.JSON(fiber.Map{"status": "ok", "message": "Opción registrada correctamente", "id": id})
}

func (ac *AdminSoporteController) EditarCategoria(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil || id <= 0 {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "ID inválido"})
	}

	var req models.CategoriaSoporte
	if err := c.BodyParser(&req); err != nil || strings.TrimSpace(req.Nombre) == "" {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Datos inválidos"})
	}

	tipo := strings.ToUpper(strings.TrimSpace(req.TipoOpcion))
	if tipo != "SISTEMA" && tipo != "SOPORTE" && tipo != "INSTALACION_SISTEMA" {
		tipo = "SOPORTE"
	}

	prioridad := strings.ToUpper(strings.TrimSpace(req.PrioridadDefecto))
	if prioridad != "ALTA" && prioridad != "MEDIA" && prioridad != "BAJA" {
		prioridad = "MEDIA"
	}

	res, err := ac.DB.Exec(`
		UPDATE public.soporte_categorias
		SET tipo_opcion = $1,
		    nombre = $2,
		    descripcion = $3,
		    prioridad_defecto = $4,
		    activo = $5
		WHERE id = $6
	`, tipo, strings.TrimSpace(req.Nombre), strings.TrimSpace(req.Descripcion), prioridad, req.Activo, id)

	if err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": err.Error()})
	}
	if af, _ := res.RowsAffected(); af == 0 {
		return c.Status(404).JSON(fiber.Map{"status": "error", "message": "Opción no encontrada"})
	}

	return c.JSON(fiber.Map{"status": "ok", "message": "Opción actualizada"})
}

func (ac *AdminSoporteController) EliminarCategoria(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil || id <= 0 {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "ID inválido"})
	}

	res, err := ac.DB.Exec(`DELETE FROM public.soporte_categorias WHERE id = $1`, id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": err.Error()})
	}
	if af, _ := res.RowsAffected(); af == 0 {
		return c.Status(404).JSON(fiber.Map{"status": "error", "message": "Opción no encontrada"})
	}

	return c.JSON(fiber.Map{"status": "ok", "message": "Opción eliminada"})
}

// ============================================================================
// CRUD USUARIOS + UNIÓN DE ASIGNACIONES (rustdesk_users + soporte_asignaciones)
// ============================================================================

func (ac *AdminSoporteController) ListarUsuarios(c *fiber.Ctx) error {
	rows, err := ac.DB.Query(`
		SELECT id,
			username,
			nombre_completo,
			COALESCE(cargo, ''),
			COALESCE(dni, ''),
			COALESCE(celular, ''),
			COALESCE(correo, ''),
			COALESCE(telefono_wsp, ''),
			COALESCE(rol, 'SOPORTE'),
			COALESCE(activo, true)
		FROM public.rustdesk_users
		ORDER BY id ASC
	`)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": err.Error()})
	}
	defer rows.Close()

	var usuarios []models.UsuarioSoporte
	for rows.Next() {
		var u models.UsuarioSoporte
		if err := rows.Scan(
			&u.ID,
			&u.Username,
			&u.NombreCompleto,
			&u.Cargo,
			&u.DNI,
			&u.Celular,
			&u.Correo,
			&u.TelegramChatID,
			&u.Rol,
			&u.Activo,
		); err == nil {
			u.CategoriaIDs = []int{}
			u.AsignacionesDet = []models.AsignacionSoporteItem{}
			usuarios = append(usuarios, u)
		}
	}

	// Cargar asignaciones por usuario
	asigRows, err := ac.DB.Query(`
		SELECT a.user_id,
		       c.id,
		       c.nombre,
		       COALESCE(c.tipo_opcion, 'SOPORTE'),
		       COALESCE(a.notificar_tg, true),
		       COALESCE(a.notificar_correo, true)
		FROM public.soporte_asignaciones a
		INNER JOIN public.soporte_categorias c ON c.id = a.categoria_id
		ORDER BY c.nombre ASC
	`)
	if err == nil {
		defer asigRows.Close()
		mapaIdx := map[int]int{}
		for i := range usuarios {
			mapaIdx[usuarios[i].ID] = i
		}
		for asigRows.Next() {
			var uid int
			var det models.AsignacionSoporteItem
			if err := asigRows.Scan(&uid, &det.CategoriaID, &det.CategoriaNombre, &det.TipoOpcion, &det.NotificarTG, &det.NotificarCorreo); err == nil {
				if idx, ok := mapaIdx[uid]; ok {
					usuarios[idx].CategoriaIDs = append(usuarios[idx].CategoriaIDs, det.CategoriaID)
					usuarios[idx].AsignacionesDet = append(usuarios[idx].AsignacionesDet, det)
				}
			}
		}
	}

	for i := range usuarios {
		if len(usuarios[i].AsignacionesDet) == 0 {
			usuarios[i].CategoriasTxt = "Sin asignar"
		} else {
			var nombres []string
			for _, d := range usuarios[i].AsignacionesDet {
				nombres = append(nombres, d.CategoriaNombre)
			}
			usuarios[i].CategoriasTxt = strings.Join(nombres, ", ")
		}
	}

	return c.JSON(fiber.Map{
		"status":   "ok",
		"usuarios": usuarios,
	})
}

func (ac *AdminSoporteController) CrearUsuario(c *fiber.Ctx) error {
	var req models.UsuarioSoporte
	if err := c.BodyParser(&req); err != nil ||
		strings.TrimSpace(req.Username) == "" ||
		strings.TrimSpace(req.NombreCompleto) == "" ||
		strings.TrimSpace(req.Password) == "" {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Usuario, nombres completos y contraseña inicial son obligatorios"})
	}

	rol := strings.ToUpper(strings.TrimSpace(req.Rol))
	if rol != "SUPERADMIN" && rol != "ADMIN" && rol != "SOPORTE" {
		rol = "SOPORTE"
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(strings.TrimSpace(req.Password)), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Error al encriptar contraseña"})
	}

	var userID int
	err = ac.DB.QueryRow(`
		INSERT INTO public.rustdesk_users
			(username, password_hash, nombre_completo, cargo, dni, celular, correo, telefono_wsp, rol, activo)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id
	`,
		strings.TrimSpace(req.Username),
		string(hash),
		strings.TrimSpace(req.NombreCompleto),
		strings.TrimSpace(req.Cargo),
		strings.TrimSpace(req.DNI),
		strings.TrimSpace(req.Celular),
		strings.TrimSpace(req.Correo),
		strings.TrimSpace(req.TelegramChatID),
		rol,
		req.Activo,
	).Scan(&userID)

	if err != nil {
		if strings.Contains(err.Error(), "23505") {
			return c.Status(409).JSON(fiber.Map{"status": "error", "message": "Ese nombre de usuario ya existe"})
		}
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": err.Error()})
	}

	if len(req.CategoriaIDs) > 0 {
		for _, catID := range req.CategoriaIDs {
			_, _ = ac.DB.Exec(`
				INSERT INTO public.soporte_asignaciones (user_id, categoria_id, notificar_tg, notificar_correo)
				VALUES ($1, $2, true, true)
				ON CONFLICT (user_id, categoria_id) DO NOTHING
			`, userID, catID)
		}
	}

	return c.JSON(fiber.Map{"status": "ok", "message": "Usuario registrado correctamente", "id": userID})
}

func (ac *AdminSoporteController) EditarUsuario(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil || id <= 0 {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "ID de usuario inválido"})
	}

	var req models.UsuarioSoporte
	if err := c.BodyParser(&req); err != nil || strings.TrimSpace(req.NombreCompleto) == "" {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Nombres completos son obligatorios"})
	}

	rol := strings.ToUpper(strings.TrimSpace(req.Rol))
	if rol != "SUPERADMIN" && rol != "ADMIN" && rol != "SOPORTE" {
		rol = "SOPORTE"
	}

	if strings.TrimSpace(req.Password) != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(strings.TrimSpace(req.Password)), bcrypt.DefaultCost)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Error al encriptar contraseña"})
		}
		_, err = ac.DB.Exec(`
			UPDATE public.rustdesk_users
			SET nombre_completo = $1,
			    cargo = $2,
			    dni = $3,
			    celular = $4,
			    correo = $5,
			    telefono_wsp = $6,
			    rol = $7,
			    activo = $8,
			    password_hash = $9
			WHERE id = $10
		`,
			strings.TrimSpace(req.NombreCompleto), // $1
			strings.TrimSpace(req.Cargo),          // $2
			strings.TrimSpace(req.DNI),            // $3
			strings.TrimSpace(req.Celular),        // $4
			strings.TrimSpace(req.Correo),         // $5
			strings.TrimSpace(req.TelegramChatID), // $6
			rol,                                   // $7
			req.Activo,                            // $8
			string(hash),                          // $9
			id,                                    // $10
		)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"status": "error", "message": err.Error()})
		}
	} else {
		_, err = ac.DB.Exec(`
			UPDATE public.rustdesk_users
			SET nombre_completo = $1,
			    cargo = $2,
			    dni = $3,
			    celular = $4,
			    correo = $5,
			    telefono_wsp = $6,
			    rol = $7,
			    activo = $8
			WHERE id = $9
		`,
			strings.TrimSpace(req.NombreCompleto), // $1
			strings.TrimSpace(req.Cargo),          // $2
			strings.TrimSpace(req.DNI),            // $3
			strings.TrimSpace(req.Celular),        // $4
			strings.TrimSpace(req.Correo),         // $5
			strings.TrimSpace(req.TelegramChatID), // $6
			rol,                                   // $7
			req.Activo,                            // $8
			id,                                    // $9
		)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"status": "error", "message": err.Error()})
		}
	}

	return c.JSON(fiber.Map{"status": "ok", "message": "Usuario actualizado"})
}

func (ac *AdminSoporteController) EliminarUsuario(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil || id <= 0 {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "ID inválido"})
	}

	res, err := ac.DB.Exec(`DELETE FROM public.rustdesk_users WHERE id = $1`, id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": err.Error()})
	}
	if af, _ := res.RowsAffected(); af == 0 {
		return c.Status(404).JSON(fiber.Map{"status": "error", "message": "Usuario no encontrado"})
	}

	return c.JSON(fiber.Map{"status": "ok", "message": "Usuario eliminado"})
}

type GuardarAsignacionesRequest struct {
	Asignaciones []models.AsignacionSoporteItem `json:"asignaciones"`
}

func (ac *AdminSoporteController) GuardarAsignacionesUsuario(c *fiber.Ctx) error {
	userID, err := c.ParamsInt("id")
	if err != nil || userID <= 0 {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "ID de usuario inválido"})
	}

	var req GuardarAsignacionesRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Formato de asignaciones inválido"})
	}

	tx, err := ac.DB.Begin()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": err.Error()})
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM public.soporte_asignaciones WHERE user_id = $1`, userID); err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": err.Error()})
	}

	for _, item := range req.Asignaciones {
		if item.CategoriaID <= 0 {
			continue
		}
		if _, err := tx.Exec(`
			INSERT INTO public.soporte_asignaciones (user_id, categoria_id, notificar_tg, notificar_correo)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (user_id, categoria_id) DO UPDATE
			SET notificar_tg = EXCLUDED.notificar_tg,
			    notificar_correo = EXCLUDED.notificar_correo
		`, userID, item.CategoriaID, item.NotificarTG, item.NotificarCorreo); err != nil {
			return c.Status(500).JSON(fiber.Map{"status": "error", "message": err.Error()})
		}
	}

	if err := tx.Commit(); err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": err.Error()})
	}

	return c.JSON(fiber.Map{"status": "ok", "message": "Asignaciones de soporte guardadas"})
}
