package handlers

import (
	"database/sql"
	"net/http"
	"os"
)

type ResetHandler struct {
	db *sql.DB
}

func NewResetHandler(db *sql.DB) *ResetHandler {
	return &ResetHandler{db: db}
}

func (h *ResetHandler) Reset(w http.ResponseWriter, r *http.Request) {
	// PROTEÇÃO: Apenas permitir em desenvolvimento
	env := os.Getenv("APP_ENV")
	if env == "production" || env == "prod" {
		sendError(w, http.StatusForbidden, "Rota de reset não disponível em produção")
		return
	}

	// Iniciar transação
	tx, err := h.db.Begin()
	if err != nil {
		sendError(w, http.StatusInternalServerError, "Erro ao iniciar transação")
		return
	}
	defer tx.Rollback()

	// 1. Deletar todas as localizações
	if _, err := tx.Exec("DELETE FROM locations"); err != nil {
		sendError(w, http.StatusInternalServerError, "Erro ao deletar localizações")
		return
	}

	// 2. Deletar todas as categorias
	if _, err := tx.Exec("DELETE FROM categories"); err != nil {
		sendError(w, http.StatusInternalServerError, "Erro ao deletar categorias")
		return
	}

	// 3. Resetar os contadores de autoincremento
	if _, err := tx.Exec("DELETE FROM sqlite_sequence WHERE name IN ('locations', 'categories')"); err != nil {
		sendError(w, http.StatusInternalServerError, "Erro ao resetar IDs")
		return
	}

	// 4. Recriar categorias padrão
	categories := []struct {
		name        string
		description string
	}{
		{"Restaurante", "Estabelecimentos de alimentação e gastronomia"},
		{"Hotel", "Hotéis, pousadas e hospedagens"},
		{"Atração Turística", "Pontos turísticos e atrações"},
		{"Parque", "Parques e áreas de lazer"},
		{"Museu", "Museus e centros culturais"},
		{"Shopping", "Centros comerciais e shopping centers"},
		{"Hospital", "Hospitais e centros de saúde"},
		{"Escola", "Instituições de ensino"},
		{"Mercado", "Supermercados e mercados"},
		{"Farmácia", "Farmácias e drogarias"},
	}

	for _, cat := range categories {
		_, err := tx.Exec(
			"INSERT INTO categories (name, description) VALUES (?, ?)",
			cat.name,
			cat.description,
		)
		if err != nil {
			sendError(w, http.StatusInternalServerError, "Erro ao criar categorias padrão")
			return
		}
	}

	// Commit da transação
	if err := tx.Commit(); err != nil {
		sendError(w, http.StatusInternalServerError, "Erro ao finalizar reset")
		return
	}

	sendSuccess(w, http.StatusOK, map[string]interface{}{
		"locations_deleted": true,
		"categories_deleted": true,
		"default_categories_created": len(categories),
		"ids_reset": true,
	}, "Banco de dados resetado com sucesso")
}
