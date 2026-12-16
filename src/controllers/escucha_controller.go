package controllers

import (
	"database/sql"
	"encoding/json"
	"os"
	"rustdesk_panel/src/models"
	"time"

	"github.com/gofiber/fiber/v2"
	_ "modernc.org/sqlite"
)

type EscuchaController struct {
	PG     *sql.DB
	DBPath string
}

func NewEscuchaController(pg *sql.DB, dbPath string) *EscuchaController {
	return &EscuchaController{PG: pg, DBPath: dbPath}
}

func (es *EscuchaController) VistaEscucha(c *fiber.Ctx) error {
	rol, _ := c.Locals("rol").(string)
	nombre, _ := c.Locals("nombre").(string)
	return c.Render("escucha", fiber.Map{
		"ActiveMenu": "escucha",
		"Rol":        rol,
		"Nombre":     nombre,
	})
}

func (es *EscuchaController) ListarDetectados(c *fiber.Ctx) error {
	peers := []models.DetectedPeer{}

	// 1. Obtener IDs ya registrados en PostgreSQL
	registradosSet := map[string]string{}
	if pgRows, err := es.PG.Query(`SELECT id, hostname FROM rustdesk_nodes`); err == nil {
		defer pgRows.Close()
		for pgRows.Next() {
			var regID, regHost string
			if err := pgRows.Scan(&regID, &regHost); err == nil {
				registradosSet[regID] = regHost
			}
		}
		_ = pgRows.Err()
	}

	// 2. Leer peers detectados en SQLite del contenedor RustDesk
	if _, err := os.Stat(es.DBPath); err == nil {
		sqldb, err := sql.Open("sqlite", "file:"+es.DBPath+"?mode=ro")
		if err == nil {
			defer sqldb.Close()

			rows, err := sqldb.Query(`SELECT id, COALESCE(info, '') FROM peer`)
			if err == nil {
				defer rows.Close()
				for rows.Next() {
					var id, rawInfo string
					if err := rows.Scan(&id, &rawInfo); err != nil {
						continue
					}

					var meta struct {
						Hostname string `json:"hostname"`
						Username string `json:"username"`
						OS       string `json:"os"`
					}
					_ = json.Unmarshal([]byte(rawInfo), &meta)

					osName := meta.OS
					if osName == "" {
						osName = "Windows"
					}

					_, yaRegistrado := registradosSet[id]

					peers = append(peers, models.DetectedPeer{
						ID:         id,
						Hostname:   meta.Hostname,
						Username:   meta.Username,
						OS:         osName,
						LastSeen:   time.Now().Format("15:04:05"),
						Online:     true,
						Registrado: yaRegistrado,
					})
				}
				_ = rows.Err()
			}
		}
	}

	return c.JSON(fiber.Map{
		"status": "ok",
		"peers":  peers,
	})
}
