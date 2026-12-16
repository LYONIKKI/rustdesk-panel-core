package models

type DatosTicketNotif struct {
	CodigoTicket      string `json:"codigo_ticket"`
	SolicitanteDNI    string `json:"solicitante_dni"`
	SolicitanteNombre string `json:"solicitante_nombre"`
	AreaServicio      string `json:"area_servicio"`
	CategoriaNombre   string `json:"categoria_nombre"`
	Prioridad         string `json:"prioridad"`
	Asunto            string `json:"asunto"`
	Descripcion       string `json:"descripcion"`
	RustDeskID        string `json:"rustdesk_id"`
	RustDeskPassTemp  string `json:"rustdesk_pass_temp"`
}

type DestinatarioNotif struct {
	UserID         int    `json:"user_id"`
	NombreCompleto string `json:"nombre_completo"`
	Cargo          string `json:"cargo"`
	Correo         string `json:"correo"`
	TelegramChatID string `json:"telegram_chat_id"`
	NotificarTG    bool   `json:"notificar_tg"`
	NotificarMail  bool   `json:"notificar_correo"`
}
