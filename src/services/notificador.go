package services

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/smtp"
	"os"
	"rustdesk_panel/src/models"
	"strconv"
	"strings"
	"time"
)

type Notificador struct {
	DB         *sql.DB
	TGToken    string
	SMTPHost   string
	SMTPPort   string
	SMTPUser   string
	SMTPPass   string
	SMTPFrom   string
	PanelBase  string
	HTTPClient *http.Client
}

func getEnvOrDefault(key, def string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	return v
}

func NewNotificador(db *sql.DB) *Notificador {
	port := getEnvOrDefault("SMTP_PORT", "587")
	user := getEnvOrDefault("SMTP_USER", "")
	from := getEnvOrDefault("SMTP_FROM", user)

	return &Notificador{
		DB:        db,
		TGToken:   getEnvOrDefault("TELEGRAM_BOT_TOKEN", ""),
		SMTPHost:  getEnvOrDefault("SMTP_HOST", "smtp.gmail.com"),
		SMTPPort:  port,
		SMTPUser:  user,
		SMTPPass:  getEnvOrDefault("SMTP_PASS", ""),
		SMTPFrom:  from,
		PanelBase: getEnvOrDefault("PANEL_BASE_URL", "http://172.16.10.240:3011"),
		HTTPClient: &http.Client{
			Timeout: 8 * time.Second,
		},
	}
}

// NotificarNuevoTicket busca los usuarios asignados a categoriaID y envía alertas por TG y Gmail en segundo plano.
func (n *Notificador) NotificarNuevoTicket(categoriaID int, ticket models.DatosTicketNotif) {
	if n == nil || n.DB == nil || categoriaID <= 0 {
		return
	}

	go func(catID int, t models.DatosTicketNotif) {
		destinatarios, err := n.obtenerDestinatariosPorCategoria(catID)
		if err != nil {
			log.Printf("⚠️ [Notificador] Error consultando asignaciones para categoría %d: %v", catID, err)
			return
		}
		if len(destinatarios) == 0 {
			log.Printf("ℹ️ [Notificador] Categoría %d sin usuarios asignados para ticket %s", catID, t.CodigoTicket)
			return
		}

		msgTG := n.formatearMensajeTelegram(t)
		asuntoMail, cuerpoMail := n.formatearCorreo(t)

		for _, d := range destinatarios {
			if d.NotificarTG && strings.TrimSpace(d.TelegramChatID) != "" {
				if err := n.enviarTelegram(strings.TrimSpace(d.TelegramChatID), msgTG); err != nil {
					log.Printf("⚠️ [Notificador TG] Falló envío a %s (%s): %v", d.NombreCompleto, d.TelegramChatID, err)
				}
			}
			if d.NotificarMail && strings.TrimSpace(d.Correo) != "" {
				if err := n.enviarGmail(strings.TrimSpace(d.Correo), asuntoMail, cuerpoMail); err != nil {
					log.Printf("⚠️ [Notificador Mail] Falló envío a %s (%s): %v", d.NombreCompleto, d.Correo, err)
				}
			}
		}
	}(categoriaID, ticket)
}

func (n *Notificador) obtenerDestinatariosPorCategoria(categoriaID int) ([]models.DestinatarioNotif, error) {
	rows, err := n.DB.Query(`
		SELECT u.id,
		       u.nombre_completo,
		       COALESCE(u.cargo, ''),
		       COALESCE(u.correo, ''),
		       COALESCE(u.telefono_wsp, ''),
		       COALESCE(a.notificar_tg, true),
		       COALESCE(a.notificar_correo, true)
		FROM public.soporte_asignaciones a
		INNER JOIN public.rustdesk_users u ON u.id = a.user_id
		WHERE a.categoria_id = $1
		  AND COALESCE(u.activo, true) = true
	`, categoriaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lista []models.DestinatarioNotif
	for rows.Next() {
		var d models.DestinatarioNotif
		if err := rows.Scan(
			&d.UserID,
			&d.NombreCompleto,
			&d.Cargo,
			&d.Correo,
			&d.TelegramChatID,
			&d.NotificarTG,
			&d.NotificarMail,
		); err == nil {
			lista = append(lista, d)
		}
	}
	return lista, rows.Err()
}

func (n *Notificador) formatearMensajeTelegram(t models.DatosTicketNotif) string {
	var sb strings.Builder
	sb.WriteString("🎫 <b>NUEVO TICKET DE SOPORTE — UEI</b>\n")
	sb.WriteString(fmt.Sprintf("<b>Código:</b> <code>%s</code>\n", escapeHTML(t.CodigoTicket)))
	sb.WriteString(fmt.Sprintf("<b>Sistema / Opción:</b> %s\n", escapeHTML(t.CategoriaNombre)))
	sb.WriteString(fmt.Sprintf("<b>Prioridad:</b> %s\n", escapeHTML(t.Prioridad)))
	sb.WriteString(fmt.Sprintf("<b>Área / Servicio:</b> %s\n", escapeHTML(t.AreaServicio)))

	solicitante := strings.TrimSpace(t.SolicitanteNombre)
	if solicitante == "" {
		solicitante = "No especificado"
	}
	sb.WriteString(fmt.Sprintf("<b>Solicitante:</b> %s (DNI: %s)\n", escapeHTML(solicitante), escapeHTML(t.SolicitanteDNI)))

	if strings.TrimSpace(t.RustDeskID) != "" {
		sb.WriteString(fmt.Sprintf("<b>RustDesk ID:</b> <code>%s</code>", escapeHTML(t.RustDeskID)))
		if strings.TrimSpace(t.RustDeskPassTemp) != "" {
			sb.WriteString(fmt.Sprintf(" | <b>Clave Temp:</b> <code>%s</code>", escapeHTML(t.RustDeskPassTemp)))
		}
		sb.WriteString("\n")
	}

	sb.WriteString(fmt.Sprintf("<b>Asunto:</b> %s\n", escapeHTML(t.Asunto)))
	sb.WriteString(fmt.Sprintf("<b>Detalle:</b> %s\n", escapeHTML(t.Descripcion)))
	sb.WriteString(fmt.Sprintf("\n🔗 <a href=\"%s/soporte\">Abrir Panel de Soporte</a>", strings.TrimRight(n.PanelBase, "/")))
	return sb.String()
}

func (n *Notificador) formatearCorreo(t models.DatosTicketNotif) (string, string) {
	asunto := fmt.Sprintf("[UEI Soporte] Ticket %s | %s (%s)", t.CodigoTicket, t.CategoriaNombre, t.Prioridad)

	solicitante := strings.TrimSpace(t.SolicitanteNombre)
	if solicitante == "" {
		solicitante = "No especificado"
	}

	var cuerpo strings.Builder
	cuerpo.WriteString("Se ha registrado un nuevo ticket asignado a tu especialidad/sistema:\r\n\r\n")
	cuerpo.WriteString(fmt.Sprintf("- Código Ticket: %s\r\n", t.CodigoTicket))
	cuerpo.WriteString(fmt.Sprintf("- Sistema / Opción: %s\r\n", t.CategoriaNombre))
	cuerpo.WriteString(fmt.Sprintf("- Prioridad: %s\r\n", t.Prioridad))
	cuerpo.WriteString(fmt.Sprintf("- Área / Servicio: %s\r\n", t.AreaServicio))
	cuerpo.WriteString(fmt.Sprintf("- Solicitante: %s (DNI: %s)\r\n", solicitante, t.SolicitanteDNI))
	if strings.TrimSpace(t.RustDeskID) != "" {
		cuerpo.WriteString(fmt.Sprintf("- RustDesk ID: %s\r\n", t.RustDeskID))
		if strings.TrimSpace(t.RustDeskPassTemp) != "" {
			cuerpo.WriteString(fmt.Sprintf("- Clave Temporal: %s\r\n", t.RustDeskPassTemp))
		}
	}
	cuerpo.WriteString(fmt.Sprintf("- Asunto: %s\r\n", t.Asunto))
	cuerpo.WriteString(fmt.Sprintf("- Descripción: %s\r\n\r\n", t.Descripcion))
	cuerpo.WriteString(fmt.Sprintf("Panel de Soporte: %s/soporte\r\n", strings.TrimRight(n.PanelBase, "/")))

	return asunto, cuerpo.String()
}

func (n *Notificador) enviarTelegram(chatID, textoHTML string) error {
	if n.TGToken == "" {
		return fmt.Errorf("TELEGRAM_BOT_TOKEN no configurado")
	}

	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", n.TGToken)
	payload := map[string]any{
		"chat_id":                  chatID,
		"text":                     textoHTML,
		"parse_mode":               "HTML",
		"disable_web_page_preview": true,
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := n.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d de Telegram API", resp.StatusCode)
	}
	return nil
}

func (n *Notificador) enviarGmail(destino, asunto, cuerpo string) error {
	if n.SMTPUser == "" || n.SMTPPass == "" {
		return fmt.Errorf("SMTP_USER o SMTP_PASS no configurados")
	}

	from := n.SMTPFrom
	if from == "" {
		from = n.SMTPUser
	}

	if _, err := strconv.Atoi(n.SMTPPort); err != nil {
		return fmt.Errorf("SMTP_PORT inválido: %s", n.SMTPPort)
	}

	addr := fmt.Sprintf("%s:%s", n.SMTPHost, n.SMTPPort)
	auth := smtp.PlainAuth("", n.SMTPUser, n.SMTPPass, n.SMTPHost)

	mensaje := strings.Join([]string{
		fmt.Sprintf("From: %s", from),
		fmt.Sprintf("To: %s", destino),
		fmt.Sprintf("Subject: %s", asunto),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
		cuerpo,
	}, "\r\n")

	return smtp.SendMail(addr, auth, from, []string{destino}, []byte(mensaje))
}

func escapeHTML(s string) string {
	r := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		"\"", "&quot;",
	)
	return r.Replace(s)
}

func (n *Notificador) EnviarPruebaTexto(chatID, correo, texto string) (string, string) {
	if strings.TrimSpace(texto) == "" {
		texto = "Prueba de envio directo desde Soporte UEI"
	}

	var resTG, resMail string

	if strings.TrimSpace(chatID) != "" {
		if err := n.enviarTelegram(strings.TrimSpace(chatID), escapeHTML(texto)); err != nil {
			resTG = err.Error()
		} else {
			resTG = "OK"
		}
	} else {
		resTG = "Sin chat_id"
	}

	if strings.TrimSpace(correo) != "" {
		if err := n.enviarGmail(strings.TrimSpace(correo), "Prueba Soporte UEI", texto); err != nil {
			resMail = err.Error()
		} else {
			resMail = "OK"
		}
	} else {
		resMail = "Sin correo"
	}

	return resTG, resMail
}
