package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/JoaoVitorFerreiro/map-maker/internal/models"
	"github.com/JoaoVitorFerreiro/map-maker/internal/repository"
	"github.com/gorilla/mux"
)

type LocationHandler struct {
    repo *repository.LocationRepository
}

func NewLocationHandler(repo *repository.LocationRepository) *LocationHandler {
    return &LocationHandler{repo: repo}
}

func (h *LocationHandler) CreateLocation(w http.ResponseWriter, r *http.Request) {
    var req models.CreateLocationRequest
    
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        sendError(w, http.StatusBadRequest, "Dados inválidos no corpo da requisição")
        return
    }
    
    // Validações básicas
    if req.Name == "" {
        sendError(w, http.StatusBadRequest, "O campo 'name' é obrigatório")
        return
    }
    
    if req.Latitude == 0 && req.Longitude == 0 {
        sendError(w, http.StatusBadRequest, "Coordenadas latitude e longitude são obrigatórias")
        return
    }
    
    if req.CategoryID == 0 {
        sendError(w, http.StatusBadRequest, "O campo 'category_id' é obrigatório")
        return
    }
    
    id, err := h.repo.Create(&req)
    if err != nil {
        if err.Error() == "FOREIGN KEY constraint failed" {
            sendError(w, http.StatusBadRequest, "Categoria inválida")
            return
        }
        sendError(w, http.StatusInternalServerError, "Erro ao criar localização")
        return
    }
    
    location, err := h.repo.GetByID(int(id))
    if err != nil {
        sendError(w, http.StatusInternalServerError, "Localização criada mas erro ao buscar dados")
        return
    }
    
    sendSuccess(w, http.StatusCreated, location, "Localização criada com sucesso")
}

func (h *LocationHandler) GetLocation(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    id, err := strconv.Atoi(vars["id"])
    if err != nil {
        sendError(w, http.StatusBadRequest, "ID inválido")
        return
    }
    
    location, err := h.repo.GetByID(id)
    if err != nil {
        if err == sql.ErrNoRows {
            sendError(w, http.StatusNotFound, "Localização não encontrada")
            return
        }
        sendError(w, http.StatusInternalServerError, "Erro ao buscar localização")
        return
    }
    
    sendSuccess(w, http.StatusOK, location, "")
}

func (h *LocationHandler) GetLocations(w http.ResponseWriter, r *http.Request) {
    var categoryID *int
    
    if catStr := r.URL.Query().Get("category_id"); catStr != "" {
        if id, err := strconv.Atoi(catStr); err == nil {
            categoryID = &id
        } else {
            sendError(w, http.StatusBadRequest, "category_id deve ser um número válido")
            return
        }
    }
    
    locations, err := h.repo.GetAll(categoryID)
    if err != nil {
        sendError(w, http.StatusInternalServerError, "Erro ao buscar localizações")
        return
    }
    
    // Se não houver resultados, retorna array vazio ao invés de null
    if locations == nil {
        locations = []models.Location{}
    }
    
    message := ""
    if categoryID != nil {
        message = "Localizações filtradas por categoria"
    }
    
    sendSuccess(w, http.StatusOK, map[string]interface{}{
        "locations": locations,
        "total":     len(locations),
    }, message)
}

func (h *LocationHandler) UpdateLocation(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    id, err := strconv.Atoi(vars["id"])
    if err != nil {
        sendError(w, http.StatusBadRequest, "ID inválido")
        return
    }
    
    // Verificar se a localização existe
    _, err = h.repo.GetByID(id)
    if err != nil {
        if err == sql.ErrNoRows {
            sendError(w, http.StatusNotFound, "Localização não encontrada")
            return
        }
        sendError(w, http.StatusInternalServerError, "Erro ao verificar localização")
        return
    }
    
    var req models.UpdateLocationRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        sendError(w, http.StatusBadRequest, "Dados inválidos no corpo da requisição")
        return
    }
    
    if err := h.repo.Update(id, &req); err != nil {
        if err.Error() == "FOREIGN KEY constraint failed" {
            sendError(w, http.StatusBadRequest, "Categoria inválida")
            return
        }
        sendError(w, http.StatusInternalServerError, "Erro ao atualizar localização")
        return
    }
    
    location, err := h.repo.GetByID(id)
    if err != nil {
        sendError(w, http.StatusInternalServerError, "Localização atualizada mas erro ao buscar dados")
        return
    }
    
    sendSuccess(w, http.StatusOK, location, "Localização atualizada com sucesso")
}

func (h *LocationHandler) DeleteLocation(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    id, err := strconv.Atoi(vars["id"])
    if err != nil {
        sendError(w, http.StatusBadRequest, "ID inválido")
        return
    }
    
    // Verificar se a localização existe
    _, err = h.repo.GetByID(id)
    if err != nil {
        if err == sql.ErrNoRows {
            sendError(w, http.StatusNotFound, "Localização não encontrada")
            return
        }
        sendError(w, http.StatusInternalServerError, "Erro ao verificar localização")
        return
    }
    
    if err := h.repo.Delete(id); err != nil {
        sendError(w, http.StatusInternalServerError, "Erro ao deletar localização")
        return
    }
    
    sendSuccess(w, http.StatusOK, map[string]int{"deleted_id": id}, "Localização deletada com sucesso")
}

func (h *LocationHandler) GetCategories(w http.ResponseWriter, r *http.Request) {
    categories, err := h.repo.GetAllCategories()
    if err != nil {
        sendError(w, http.StatusInternalServerError, "Erro ao buscar categorias")
        return
    }
    
    // Se não houver resultados, retorna array vazio ao invés de null
    if categories == nil {
        categories = []models.Category{}
    }
    
    sendSuccess(w, http.StatusOK, map[string]interface{}{
        "categories": categories,
        "total":      len(categories),
    }, "")
}