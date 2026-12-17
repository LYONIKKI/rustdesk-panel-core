package models

type CategoriaSoporte struct {
	ID               int    `json:"id"`
	TipoOpcion       string `json:"tipo_opcion"` // SISTEMA | SOPORTE | INSTALACION_SISTEMA
	Nombre           string `json:"nombre"`
	Descripcion      string `json:"descripcion"`
	PrioridadDefecto string `json:"prioridad_defecto"`
	Activo           bool   `json:"activo"`
}

type AsignacionSoporteItem struct {
	CategoriaID     int    `json:"categoria_id"`
	CategoriaNombre string `json:"categoria_nombre"`
	TipoOpcion      string `json:"tipo_opcion"`
	NotificarTG     bool   `json:"notificar_tg"`
	NotificarCorreo bool   `json:"notificar_correo"`
}

type UsuarioSoporte struct {
	ID              int                     `json:"id"`
	Username        string                  `json:"username"`
	Password        string                  `json:"password,omitempty"`
	NombreCompleto  string                  `json:"nombre_completo"`
	DNI             string                  `json:"dni"`
	Celular         string                  `json:"celular"`
	Correo          string                  `json:"correo"`
	TelegramChatID  string                  `json:"telefono_wsp"` // Chat ID / contacto TG en rustdesk_users
	Rol             string                  `json:"rol"`          // SUPERADMIN | ADMIN | SOPORTE
	Activo          bool                    `json:"activo"`
	CategoriaIDs    []int                   `json:"categoria_ids"`
	CategoriasTxt   string                  `json:"categorias_txt"`
	AsignacionesDet []AsignacionSoporteItem `json:"asignaciones_det"`
	Cargo           string                  `json:"cargo"`
}

type TicketSoporte struct {
	ID                   int    `json:"id"`
	CodigoTicket         string `json:"codigo_ticket"`
	SolicitanteDNI       string `json:"solicitante_dni"`
	SolicitanteNombre    string `json:"solicitante_nombre"`
	AreaServicio         string `json:"area_servicio"`
	CategoriaID          int    `json:"categoria_id"`
	CategoriaNombre      string `json:"categoria_nombre"`
	RustDeskID           string `json:"rustdesk_id"`
	RustDeskPassTemp     string `json:"rustdesk_pass_temp"`
	Prioridad            string `json:"prioridad"`
	Asunto               string `json:"asunto"`
	Descripcion          string `json:"descripcion"`
	Estado               string `json:"estado"`
	AsignadoUserID       int    `json:"asignado_user_id"`
	AsignadoNombre       string `json:"asignado_nombre"`
	SolucionDetalle      string `json:"solucion_detalle"`
	CreatedAt            string `json:"created_at"`
	AttendedAt           string `json:"attended_at"`
	ClosedAt             string `json:"closed_at"`
	SolicitanteWsp       string `json:"solicitante_wsp"`
	EquipoID             int    `json:"equipo_id"`
	EquipoReferencia     string `json:"equipo_referencia"`
	EstadoEquipo         string `json:"estado_equipo"`
	RecomendacionSoporte string `json:"recomendacion_soporte"`
}

type TicketHistorialItem struct {
	ID            int    `json:"id"`
	TicketID      int    `json:"ticket_id"`
	ActorUserID   int    `json:"actor_user_id"`
	ActorEtiqueta string `json:"actor_etiqueta"`
	Accion        string `json:"accion"`
	Comentario    string `json:"comentario"`
	CreatedAt     string `json:"created_at"`
}
