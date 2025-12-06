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

type CategoryHandler struct {
    repo *repository.CategoryRepository
}

func NewCategoryHandler(repo *repository.CategoryRepository) *CategoryHandler {
    return &CategoryHandler{repo: repo}
}

func (h *CategoryHandler) CreateCategory(w http.ResponseWriter, r *http.Request) {
    var req models.CreateCategoryRequest
    
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        sendError(w, http.StatusBadRequest, "Dados inválidos no corpo da requisição")
        return
    }
    
    if req.Name == "" {
        sendError(w, http.StatusBadRequest, "O campo 'name' é obrigatório")
        return
    }
    
    id, err := h.repo.Create(&req)
    if err != nil {
        if err.Error() == "UNIQUE constraint failed: categories.name" {
            sendError(w, http.StatusConflict, "Já existe uma categoria com este nome")
            return
        }
        sendError(w, http.StatusInternalServerError, "Erro ao criar categoria")
        return
    }
    
    category, err := h.repo.GetByID(int(id))
    if err != nil {
        sendError(w, http.StatusInternalServerError, "Categoria criada mas erro ao buscar dados")
        return
    }
    
    sendSuccess(w, http.StatusCreated, category, "Categoria criada com sucesso")
}

func (h *CategoryHandler) GetCategories(w http.ResponseWriter, r *http.Request) {
    categories, err := h.repo.GetAll()
    if err != nil {
        sendError(w, http.StatusInternalServerError, "Erro ao buscar categorias")
        return
    }
    
    if categories == nil {
        categories = []models.Category{}
    }
    
    sendSuccess(w, http.StatusOK, map[string]interface{}{
        "categories": categories,
        "total":      len(categories),
    }, "")
}

func (h *CategoryHandler) GetCategory(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    id, err := strconv.Atoi(vars["id"])
    if err != nil {
        sendError(w, http.StatusBadRequest, "ID inválido")
        return
    }
    
    category, err := h.repo.GetByID(id)
    if err != nil {
        if err == sql.ErrNoRows {
            sendError(w, http.StatusNotFound, "Categoria não encontrada")
            return
        }
        sendError(w, http.StatusInternalServerError, "Erro ao buscar categoria")
        return
    }
    
    sendSuccess(w, http.StatusOK, category, "")
}

func (h *CategoryHandler) UpdateCategory(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    id, err := strconv.Atoi(vars["id"])
    if err != nil {
        sendError(w, http.StatusBadRequest, "ID inválido")
        return
    }
    
    _, err = h.repo.GetByID(id)
    if err != nil {
        if err == sql.ErrNoRows {
            sendError(w, http.StatusNotFound, "Categoria não encontrada")
            return
        }
        sendError(w, http.StatusInternalServerError, "Erro ao verificar categoria")
        return
    }
    
    var req models.UpdateCategoryRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        sendError(w, http.StatusBadRequest, "Dados inválidos no corpo da requisição")
        return
    }
    
    if err := h.repo.Update(id, &req); err != nil {
        if err.Error() == "UNIQUE constraint failed: categories.name" {
            sendError(w, http.StatusConflict, "Já existe uma categoria com este nome")
            return
        }
        sendError(w, http.StatusInternalServerError, "Erro ao atualizar categoria")
        return
    }
    
    category, err := h.repo.GetByID(id)
    if err != nil {
        sendError(w, http.StatusInternalServerError, "Categoria atualizada mas erro ao buscar dados")
        return
    }
    
    sendSuccess(w, http.StatusOK, category, "Categoria atualizada com sucesso")
}

func (h *CategoryHandler) DeleteCategory(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    id, err := strconv.Atoi(vars["id"])
    if err != nil {
        sendError(w, http.StatusBadRequest, "ID inválido")
        return
    }
    
    _, err = h.repo.GetByID(id)
    if err != nil {
        if err == sql.ErrNoRows {
            sendError(w, http.StatusNotFound, "Categoria não encontrada")
            return
        }
        sendError(w, http.StatusInternalServerError, "Erro ao verificar categoria")
        return
    }
    
    // Verificar se há localizações usando esta categoria
    hasLocations, err := h.repo.HasLocations(id)
    if err != nil {
        sendError(w, http.StatusInternalServerError, "Erro ao verificar localizações")
        return
    }
    
    if hasLocations {
        sendError(w, http.StatusConflict, "Não é possível deletar categoria com localizações associadas")
        return
    }
    
    if err := h.repo.Delete(id); err != nil {
        sendError(w, http.StatusInternalServerError, "Erro ao deletar categoria")
        return
    }
    
    sendSuccess(w, http.StatusOK, map[string]int{"deleted_id": id}, "Categoria deletada com sucesso")
}