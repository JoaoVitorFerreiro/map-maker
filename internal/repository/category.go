package repository

import (
	"database/sql"

	"github.com/JoaoVitorFerreiro/map-maker/internal/models"
)

type CategoryRepository struct {
    db *sql.DB
}

func NewCategoryRepository(db *sql.DB) *CategoryRepository {
    return &CategoryRepository{db: db}
}

func (r *CategoryRepository) Create(cat *models.CreateCategoryRequest) (int64, error) {
    query := `INSERT INTO categories (name, description) VALUES (?, ?)`
    result, err := r.db.Exec(query, cat.Name, cat.Description)
    if err != nil {
        return 0, err
    }
    return result.LastInsertId()
}

func (r *CategoryRepository) GetByID(id int) (*models.Category, error) {
    query := `SELECT id, name, description, created_at FROM categories WHERE id = ?`
    
    var cat models.Category
    err := r.db.QueryRow(query, id).Scan(&cat.ID, &cat.Name, &cat.Description, &cat.CreatedAt)
    if err != nil {
        return nil, err
    }
    
    return &cat, nil
}

func (r *CategoryRepository) GetAll() ([]models.Category, error) {
    query := `SELECT id, name, description, created_at FROM categories ORDER BY name`
    
    rows, err := r.db.Query(query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var categories []models.Category
    for rows.Next() {
        var cat models.Category
        err := rows.Scan(&cat.ID, &cat.Name, &cat.Description, &cat.CreatedAt)
        if err != nil {
            return nil, err
        }
        categories = append(categories, cat)
    }
    
    return categories, nil
}

func (r *CategoryRepository) Update(id int, cat *models.UpdateCategoryRequest) error {
    current, err := r.GetByID(id)
    if err != nil {
        return err
    }
    
    name := cat.Name
    if name == "" {
        name = current.Name
    }
    
    description := cat.Description
    if description == "" && cat.Description == "" {
        description = current.Description
    }
    
    query := `UPDATE categories SET name = ?, description = ? WHERE id = ?`
    _, err = r.db.Exec(query, name, description, id)
    return err
}

func (r *CategoryRepository) Delete(id int) error {
    query := `DELETE FROM categories WHERE id = ?`
    _, err := r.db.Exec(query, id)
    return err
}

func (r *CategoryRepository) HasLocations(id int) (bool, error) {
    query := `SELECT COUNT(*) FROM locations WHERE category_id = ?`
    
    var count int
    err := r.db.QueryRow(query, id).Scan(&count)
    if err != nil {
        return false, err
    }
    
    return count > 0, nil
}