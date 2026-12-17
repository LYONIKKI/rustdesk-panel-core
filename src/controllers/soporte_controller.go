package controllers

import (
	"database/sql"
	"fmt"
	"rustdesk_panel/src/models"
	"rustdesk_panel/src/services"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

type SoporteController struct {
	DB          *sql.DB
	Notificador *services.Notificador
}

func NewSoporteController(db *sql.DB, notificador *services.Notificador) *SoporteController {
	return &SoporteController{
		DB:          db,
		Notificador: notificador,
	}
}

// ============================================================================
// VISTAS HTML (Panel de Soporte + Seguimiento)
// ============================================================================

func (sc *SoporteController) VistaSoporte(c *fiber.Ctx) error {
	rol, _ := c.Locals("rol").(string)
	nombre, _ := c.Locals("nombre").(string)

	return c.Render("soporte", fiber.Map{
		"ActiveMenu": "soporte",
		"Rol":        rol,
		"Nombre":     nombre,
	})
}

func (sc *SoporteController) VistaSeguimiento(c *fiber.Ctx) error {
	rol, _ := c.Locals("rol").(string)
	nombre, _ := c.Locals("nombre").(string)

	return c.Render("seguimiento", fiber.Map{
		"ActiveMenu": "seguimiento",
		"Rol":        rol,
		"Nombre":     nombre,
	})
}

// ============================================================================
// API: LISTAR TICKETS (con filtro automático por rol)
// SOPORTE: ve solo los tickets asignados a él o de categorías asignadas a él
// ADMIN / SUPERADMIN: ven todos los tickets
// ============================================================================

func (sc *SoporteController) ListarTickets(c *fiber.Ctx) error {
	rol, _ := c.Locals("rol").(string)
	userID, _ := c.Locals("user_id").(int)
	estadoFiltro := strings.ToUpper(strings.TrimSpace(c.Query("estado")))

	baseQuery := `
		SELECT t.id,
		       t.codigo_ticket,
		       t.solicitante_dni,
		       COALESCE(t.solicitante_nombre, ''),
		       t.area_servicio,
		       COALESCE(t.categoria_id, 0),
		       COALESCE(cat.nombre, 'Sin categoría'),
		       COALESCE(t.rustdesk_id, ''),
		       COALESCE(t.rustdesk_pass_temp, ''),
		       t.prioridad,
		       t.asunto,
		       t.descripcion,
		       t.estado,
		       COALESCE(t.asignado_user_id, 0),
		       COALESCE(u.nombre_completo, 'Sin asignar'),
		       COALESCE(t.solucion_detalle, ''),
		       TO_CHAR(t.created_at, 'YYYY-MM-DD HH24:MI'),
		       COALESCE(TO_CHAR(t.attended_at, 'YYYY-MM-DD HH24:MI'), ''),
		       COALESCE(TO_CHAR(t.closed_at, 'YYYY-MM-DD HH24:MI'), ''),
			   COALESCE(t.equipo_id, 0),
		       COALESCE(t.equipo_referencia, ''),
		       COALESCE(t.estado_equipo, ''),
		       COALESCE(t.recomendacion_soporte, '')		
	    FROM public.soporte_tickets t
		LEFT JOIN public.soporte_categorias cat ON cat.id = t.categoria_id
		LEFT JOIN public.rustdesk_users u ON u.id = t.asignado_user_id
		WHERE 1=1
	`

	var args []any
	argIdx := 1

	if strings.ToUpper(rol) == "SOPORTE" && userID > 0 {
		baseQuery += fmt.Sprintf(`
			AND (
				t.asignado_user_id = $%d
				OR EXISTS (
					SELECT 1 FROM public.soporte_asignaciones sa
					WHERE sa.categoria_id = t.categoria_id
					  AND sa.user_id = $%d
				)
			)
		`, argIdx, argIdx)
		args = append(args, userID)
		argIdx++
	}

	if estadoFiltro != "" && estadoFiltro != "TODOS" {
		baseQuery += fmt.Sprintf(` AND t.estado = $%d`, argIdx)
		args = append(args, estadoFiltro)
		argIdx++
	}

	baseQuery += ` ORDER BY t.id DESC`

	rows, err := sc.DB.Query(baseQuery, args...)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": err.Error()})
	}
	defer rows.Close()

	var tickets []models.TicketSoporte
	for rows.Next() {
		var t models.TicketSoporte
		if err := rows.Scan(
			&t.ID,
			&t.CodigoTicket,
			&t.SolicitanteDNI,
			&t.SolicitanteNombre,
			&t.AreaServicio,
			&t.CategoriaID,
			&t.CategoriaNombre,
			&t.RustDeskID,
			&t.RustDeskPassTemp,
			&t.Prioridad,
			&t.Asunto,
			&t.Descripcion,
			&t.Estado,
			&t.AsignadoUserID,
			&t.AsignadoNombre,
			&t.SolucionDetalle,
			&t.CreatedAt,
			&t.AttendedAt,
			&t.ClosedAt,
			&t.EquipoID,
			&t.EquipoReferencia,
			&t.EstadoEquipo,
			&t.RecomendacionSoporte,
		); err == nil {
			tickets = append(tickets, t)
		}
	}

	return c.JSON(fiber.Map{
		"status":  "ok",
		"tickets": tickets,
	})
}

// ============================================================================
// API: CREAR TICKET + HISTORIAL + NOTIFICACIÓN TG/GMAIL
// ============================================================================

type CrearTicketRequest struct {
	SolicitanteDNI    string `json:"solicitante_dni"`
	SolicitanteNombre string `json:"solicitante_nombre"`
	AreaServicio      string `json:"area_servicio"`
	CategoriaID       int    `json:"categoria_id"`
	RustDeskID        string `json:"rustdesk_id"`
	RustDeskPassTemp  string `json:"rustdesk_pass_temp"`
	Prioridad         string `json:"prioridad"`
	Asunto            string `json:"asunto"`
	Descripcion       string `json:"descripcion"`
}

func (sc *SoporteController) CrearTicket(c *fiber.Ctx) error {
	var req CrearTicketRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Datos de ticket inválidos"})
	}

	req.SolicitanteDNI = strings.TrimSpace(req.SolicitanteDNI)
	req.SolicitanteNombre = strings.TrimSpace(req.SolicitanteNombre)
	req.AreaServicio = strings.TrimSpace(req.AreaServicio)
	req.Asunto = strings.TrimSpace(req.Asunto)
	req.Descripcion = strings.TrimSpace(req.Descripcion)
	req.RustDeskID = strings.TrimSpace(req.RustDeskID)
	req.RustDeskPassTemp = strings.TrimSpace(req.RustDeskPassTemp)

	if req.SolicitanteDNI == "" || req.AreaServicio == "" || req.CategoriaID <= 0 || req.Asunto == "" || req.Descripcion == "" {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "DNI, área/servicio, sistema/opción, asunto y descripción son obligatorios"})
	}

	// Obtener nombre y prioridad por defecto de la categoría
	var categoriaNombre, prioDefecto string
	err := sc.DB.QueryRow(`
		SELECT nombre, COALESCE(prioridad_defecto, 'MEDIA')
		FROM public.soporte_categorias
		WHERE id = $1
	`, req.CategoriaID).Scan(&categoriaNombre, &prioDefecto)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "La opción/sistema seleccionado no existe"})
	}

	prioridad := strings.ToUpper(strings.TrimSpace(req.Prioridad))
	if prioridad != "ALTA" && prioridad != "MEDIA" && prioridad != "BAJA" {
		prioridad = prioDefecto
	}

	// Buscar primer usuario activo asignado a esta categoría para pre-asignación
	var asignadoUserID sql.NullInt64
	_ = sc.DB.QueryRow(`
		SELECT a.user_id
		FROM public.soporte_asignaciones a
		INNER JOIN public.rustdesk_users u ON u.id = a.user_id
		WHERE a.categoria_id = $1
		  AND COALESCE(u.activo, true) = true
		ORDER BY a.id ASC
		LIMIT 1
	`, req.CategoriaID).Scan(&asignadoUserID)

	// Generar código correlativo con la secuencia de PostgreSQL (ej. 2026-000001)
	var corr int64
	if err := sc.DB.QueryRow(`SELECT nextval('public.soporte_ticket_correlativo_seq')`).Scan(&corr); err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Error generando código de ticket: " + err.Error()})
	}
	codigoTicket := fmt.Sprintf("%d-%06d", time.Now().Year(), corr)

	var ticketID int
	err = sc.DB.QueryRow(`
		INSERT INTO public.soporte_tickets (
			codigo_ticket, solicitante_dni, solicitante_nombre, area_servicio,
			categoria_id, rustdesk_id, rustdesk_pass_temp, prioridad,
			asunto, descripcion, estado, asignado_user_id
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, 'PENDIENTE', $11)
		RETURNING id
	`,
		codigoTicket, req.SolicitanteDNI, req.SolicitanteNombre, req.AreaServicio,
		req.CategoriaID, req.RustDeskID, req.RustDeskPassTemp, prioridad,
		req.Asunto, req.Descripcion, asignadoUserID,
	).Scan(&ticketID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": err.Error()})
	}

	// Registrar en bitácora / historial
	actorID, _ := c.Locals("user_id").(int)
	actorNombre, _ := c.Locals("nombre").(string)
	if strings.TrimSpace(actorNombre) == "" {
		actorNombre = req.SolicitanteNombre
	}
	if strings.TrimSpace(actorNombre) == "" {
		actorNombre = "DNI " + req.SolicitanteDNI
	}

	var actorNull sql.NullInt64
	if actorID > 0 {
		actorNull = sql.NullInt64{Int64: int64(actorID), Valid: true}
	}

	_, _ = sc.DB.Exec(`
		INSERT INTO public.soporte_ticket_historial (ticket_id, actor_user_id, actor_etiqueta, accion, comentario)
		VALUES ($1, $2, $3, 'CREADO', $4)
	`, ticketID, actorNull, actorNombre, "Ticket registrado en categoría: "+categoriaNombre)

	// Disparar notificaciones por Telegram y Gmail en segundo plano
	if sc.Notificador != nil {
		sc.Notificador.NotificarNuevoTicket(req.CategoriaID, models.DatosTicketNotif{
			CodigoTicket:      codigoTicket,
			SolicitanteDNI:    req.SolicitanteDNI,
			SolicitanteNombre: req.SolicitanteNombre,
			AreaServicio:      req.AreaServicio,
			CategoriaNombre:   categoriaNombre,
			Prioridad:         prioridad,
			Asunto:            req.Asunto,
			Descripcion:       req.Descripcion,
			RustDeskID:        req.RustDeskID,
			RustDeskPassTemp:  req.RustDeskPassTemp,
		})
	}

	return c.JSON(fiber.Map{
		"status":        "ok",
		"message":       "Ticket registrado correctamente",
		"id":            ticketID,
		"codigo_ticket": codigoTicket,
	})
}

// ============================================================================
// API: ACTUALIZAR ESTADO / ATENDER / RESOLVER TICKET
// ============================================================================

type ActualizarEstadoTicketRequest struct {
	Estado          string `json:"estado"`
	SolucionDetalle string `json:"solucion_detalle"`
	Comentario      string `json:"comentario"`
}

func (sc *SoporteController) ActualizarEstadoTicket(c *fiber.Ctx) error {
	ticketID, err := c.ParamsInt("id")
	if err != nil || ticketID <= 0 {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "ID de ticket inválido"})
	}

	var req ActualizarEstadoTicketRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Datos inválidos"})
	}

	estado := strings.ToUpper(strings.TrimSpace(req.Estado))
	if estado != "PENDIENTE" && estado != "EN_ATENCION" && estado != "RESUELTO" && estado != "CERRADO" {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Estado no válido"})
	}

	actorID, _ := c.Locals("user_id").(int)
	actorNombre, _ := c.Locals("nombre").(string)
	if strings.TrimSpace(actorNombre) == "" {
		actorNombre = "Técnico UEI"
	}

	var actorNull sql.NullInt64
	if actorID > 0 {
		actorNull = sql.NullInt64{Int64: int64(actorID), Valid: true}
	}

	solucion := strings.TrimSpace(req.SolucionDetalle)

	_, err = sc.DB.Exec(`
		UPDATE public.soporte_tickets
		SET estado = $1::text,
		    solucion_detalle = CASE WHEN $2::text <> '' THEN $2::text ELSE solucion_detalle END,
		    asignado_user_id = COALESCE(asignado_user_id, $3),
		    attended_at = CASE WHEN $1::text = 'EN_ATENCION' AND attended_at IS NULL THEN CURRENT_TIMESTAMP ELSE attended_at END,
		    closed_at = CASE WHEN $1::text IN ('RESUELTO', 'CERRADO') THEN CURRENT_TIMESTAMP ELSE closed_at END
		WHERE id = $4
	`, estado, solucion, actorNull, ticketID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": err.Error()})
	}

	comentario := strings.TrimSpace(req.Comentario)
	if comentario == "" {
		if solucion != "" {
			comentario = solucion
		} else {
			comentario = "Estado actualizado a " + estado
		}
	}

	_, _ = sc.DB.Exec(`
		INSERT INTO public.soporte_ticket_historial (ticket_id, actor_user_id, actor_etiqueta, accion, comentario)
		VALUES ($1, $2, $3, $4, $5)
	`, ticketID, actorNull, actorNombre, estado, comentario)

	return c.JSON(fiber.Map{
		"status":  "ok",
		"message": "Ticket actualizado a " + estado,
	})
}

// ============================================================================
// API: HISTORIAL / SEGUIMIENTO DE UN TICKET
// ============================================================================

func (sc *SoporteController) HistorialTicket(c *fiber.Ctx) error {
	ticketID, err := c.ParamsInt("id")
	if err != nil || ticketID <= 0 {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "ID de ticket inválido"})
	}

	rows, err := sc.DB.Query(`
		SELECT id,
		       ticket_id,
		       COALESCE(actor_user_id, 0),
		       actor_etiqueta,
		       accion,
		       COALESCE(comentario, ''),
		       TO_CHAR(created_at, 'YYYY-MM-DD HH24:MI:SS')
		FROM public.soporte_ticket_historial
		WHERE ticket_id = $1
		ORDER BY id DESC
	`, ticketID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": err.Error()})
	}
	defer rows.Close()

	var items []models.TicketHistorialItem
	for rows.Next() {
		var h models.TicketHistorialItem
		if err := rows.Scan(
			&h.ID,
			&h.TicketID,
			&h.ActorUserID,
			&h.ActorEtiqueta,
			&h.Accion,
			&h.Comentario,
			&h.CreatedAt,
		); err == nil {
			items = append(items, h)
		}
	}

	return c.JSON(fiber.Map{
		"status":    "ok",
		"historial": items,
	})
}
func (sc *SoporteController) ProbarEnvio(c *fiber.Ctx) error {
	var req struct {
		ChatID string `json:"chat_id"`
		Correo string `json:"correo"`
		Texto  string `json:"texto"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "JSON inválido"})
	}

	var resTG, resMail string
	if sc.Notificador != nil {
		resTG, resMail = sc.Notificador.EnviarPruebaTexto(req.ChatID, req.Correo, req.Texto)
	}

	return c.JSON(fiber.Map{
		"status": "ok",
		"tg":     resTG,
		"gmail":  resMail,
	})
}

// ============================================================================
// VISTAS Y API PÚBLICA (Para que el usuario abra su ticket sin iniciar sesión)
// ============================================================================

func (sc *SoporteController) VistaSolicitarSoporte(c *fiber.Ctx) error {
	return c.Render("solicitar_soporte", fiber.Map{})
}

func (sc *SoporteController) ListarCategoriasPublicas(c *fiber.Ctx) error {
	rows, err := sc.DB.Query(`
		SELECT id, nombre, COALESCE(tipo_opcion, 'SOPORTE'), COALESCE(prioridad_defecto, 'MEDIA')
		FROM public.soporte_categorias
		WHERE COALESCE(activo, true) = true
		ORDER BY nombre ASC
	`)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": err.Error()})
	}
	defer rows.Close()

	var categorias []fiber.Map
	for rows.Next() {
		var id int
		var nombre, tipo, prio string
		if err := rows.Scan(&id, &nombre, &tipo, &prio); err == nil {
			categorias = append(categorias, fiber.Map{
				"id":                id,
				"nombre":            nombre,
				"tipo_opcion":       tipo,
				"prioridad_defecto": prio,
			})
		}
	}

	return c.JSON(fiber.Map{
		"status":     "ok",
		"categorias": categorias,
	})
}
func (sc *SoporteController) VistaPortalPublico(c *fiber.Ctx) error {
	return c.Render("portal_publico", fiber.Map{})
}

func (sc *SoporteController) ConsultarTicketPublico(c *fiber.Ctx) error {
	codigo := strings.ToUpper(strings.TrimSpace(c.Params("codigo")))
	if codigo == "" {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Ingrese un número de ticket"})
	}

	var t struct {
		ID                int    `json:"id"`
		CodigoTicket      string `json:"codigo_ticket"`
		SolicitanteNombre string `json:"solicitante_nombre"`
		AreaServicio      string `json:"area_servicio"`
		CategoriaNombre   string `json:"categoria_nombre"`
		Prioridad         string `json:"prioridad"`
		Asunto            string `json:"asunto"`
		Estado            string `json:"estado"`
		AsignadoNombre    string `json:"asignado_nombre"`
		AsignadoCargo     string `json:"asignado_cargo"`
		SolucionDetalle   string `json:"solucion_detalle"`
		UltimoAviso       string `json:"ultimo_aviso"`
		CreatedAt         string `json:"created_at"`
		ClosedAt          string `json:"closed_at"`
	}

	err := sc.DB.QueryRow(`
		SELECT t.id,
		       t.codigo_ticket,
		       COALESCE(t.solicitante_nombre, 'Usuario'),
		       t.area_servicio,
		       COALESCE(cat.nombre, 'Sin categoría'),
		       t.prioridad,
		       t.asunto,
		       t.estado,
		       COALESCE(u.nombre_completo, 'En espera de asignación'),
		       COALESCE(u.cargo, ''),
		       COALESCE(t.solucion_detalle, ''),
		       COALESCE((
		           SELECT h.comentario
		           FROM public.soporte_ticket_historial h
		           WHERE h.ticket_id = t.id
		             AND COALESCE(h.comentario, '') <> ''
		           ORDER BY h.id DESC
		           LIMIT 1
		       ), ''),
		       TO_CHAR(t.created_at, 'YYYY-MM-DD HH24:MI'),
		       COALESCE(TO_CHAR(t.closed_at, 'YYYY-MM-DD HH24:MI'), '')
		FROM public.soporte_tickets t
		LEFT JOIN public.soporte_categorias cat ON cat.id = t.categoria_id
		LEFT JOIN public.rustdesk_users u ON u.id = t.asignado_user_id
		WHERE UPPER(t.codigo_ticket) = $1
		LIMIT 1
	`, codigo).Scan(
		&t.ID, &t.CodigoTicket, &t.SolicitanteNombre, &t.AreaServicio,
		&t.CategoriaNombre, &t.Prioridad, &t.Asunto, &t.Estado,
		&t.AsignadoNombre, &t.AsignadoCargo, &t.SolucionDetalle, &t.UltimoAviso,
		&t.CreatedAt, &t.ClosedAt,
	)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"status": "error", "message": "No se encontró ningún ticket con ese código"})
	}

	return c.JSON(fiber.Map{
		"status": "ok",
		"ticket": t,
	})
}
