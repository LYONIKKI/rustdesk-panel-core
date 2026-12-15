package controllers

import (
	"database/sql"
	"rustdesk_panel/src/models"

	"github.com/gofiber/fiber/v2"
)

func GetDashboard(db *sql.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		rows, err := db.Query("SELECT id, hostname, ip_address, status, updated_at FROM rustdesk_nodes ORDER BY updated_at DESC")
		if err != nil {
			return c.Render("dashboard", fiber.Map{
				"Nodes": []models.Node{},
			})
		}
		defer rows.Close()

		var nodes []models.Node
		for rows.Next() {
			var n models.Node
			var hostname, ipAddress, status, updatedAt sql.NullString
			if err := rows.Scan(&n.ID, &hostname, &ipAddress, &status, &updatedAt); err != nil {
				continue
			}
			n.Hostname = hostname.String
			n.IpAddress = ipAddress.String
			n.Status = status.String
			n.UpdatedAt = updatedAt.String
			nodes = append(nodes, n)
		}

		if err = rows.Err(); err != nil {
			return c.Status(500).SendString("Error leyendo los registros: " + err.Error())
		}

		return c.Render("dashboard", fiber.Map{
			"Nodes": nodes,
		})
	}
}
