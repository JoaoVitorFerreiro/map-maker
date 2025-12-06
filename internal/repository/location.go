package repository

import (
	"database/sql"

	"github.com/JoaoVitorFerreiro/map-maker/internal/models"
)

type LocationRepository struct {
    db *sql.DB
}

func NewLocationRepository(db *sql.DB) *LocationRepository {
    return &LocationRepository{db: db}
}

func (r *LocationRepository) Create(loc *models.CreateLocationRequest) (int64, error) {
    query := `
        INSERT INTO locations (name, address, latitude, longitude, category_id)
        VALUES (?, ?, ?, ?, ?)
    `
    
    result, err := r.db.Exec(query, loc.Name, loc.Address, loc.Latitude, loc.Longitude, loc.CategoryID)
    if err != nil {
        return 0, err
    }
    
    return result.LastInsertId()
}

func (r *LocationRepository) GetByID(id int) (*models.Location, error) {
    query := `
        SELECT l.id, l.name, l.address, l.latitude, l.longitude, l.category_id,
               l.created_at, l.updated_at, c.name, c.description
        FROM locations l
        JOIN categories c ON l.category_id = c.id
        WHERE l.id = ?
    `
    
    var loc models.Location
    var cat models.Category
    
    err := r.db.QueryRow(query, id).Scan(
        &loc.ID, &loc.Name, &loc.Address, &loc.Latitude, &loc.Longitude,
        &loc.CategoryID, &loc.CreatedAt, &loc.UpdatedAt,
        &cat.Name, &cat.Description,
    )
    
    if err != nil {
        return nil, err
    }
    
    cat.ID = loc.CategoryID
    loc.Category = &cat
    
    return &loc, nil
}

func (r *LocationRepository) GetAll(categoryID *int) ([]models.Location, error) {
    query := `
        SELECT l.id, l.name, l.address, l.latitude, l.longitude, l.category_id,
               l.created_at, l.updated_at, c.name, c.description
        FROM locations l
        JOIN categories c ON l.category_id = c.id
    `
    
    var args []interface{}
    if categoryID != nil {
        query += " WHERE l.category_id = ?"
        args = append(args, *categoryID)
    }
    
    query += " ORDER BY l.created_at DESC"
    
    rows, err := r.db.Query(query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var locations []models.Location
    
    for rows.Next() {
        var loc models.Location
        var cat models.Category
        
        err := rows.Scan(
            &loc.ID, &loc.Name, &loc.Address, &loc.Latitude, &loc.Longitude,
            &loc.CategoryID, &loc.CreatedAt, &loc.UpdatedAt,
            &cat.Name, &cat.Description,
        )
        
        if err != nil {
            return nil, err
        }
        
        cat.ID = loc.CategoryID
        loc.Category = &cat
        locations = append(locations, loc)
    }
    
    return locations, nil
}

func (r *LocationRepository) Update(id int, loc *models.UpdateLocationRequest) error {
    // Buscar dados atuais para fazer merge
    current, err := r.GetByID(id)
    if err != nil {
        return err
    }
    
    // Usar valores atuais se novos valores não forem fornecidos
    name := loc.Name
    if name == "" {
        name = current.Name
    }
    
    address := loc.Address
    if address == "" && loc.Address == "" {
        address = current.Address
    }
    
    latitude := loc.Latitude
    if latitude == 0 {
        latitude = current.Latitude
    }
    
    longitude := loc.Longitude
    if longitude == 0 {
        longitude = current.Longitude
    }
    
    categoryID := loc.CategoryID
    if categoryID == 0 {
        categoryID = current.CategoryID
    }
    
    query := `
        UPDATE locations 
        SET name = ?, address = ?, latitude = ?, longitude = ?, category_id = ?, updated_at = CURRENT_TIMESTAMP
        WHERE id = ?
    `
    
    _, err = r.db.Exec(query, name, address, latitude, longitude, categoryID, id)
    return err
}

func (r *LocationRepository) Delete(id int) error {
    query := "DELETE FROM locations WHERE id = ?"
    result, err := r.db.Exec(query, id)
    if err != nil {
        return err
    }
    
    rows, err := result.RowsAffected()
    if err != nil {
        return err
    }
    
    if rows == 0 {
        return sql.ErrNoRows
    }
    
    return nil
}

func (r *LocationRepository) GetAllCategories() ([]models.Category, error) {
    query := "SELECT id, name, description, created_at FROM categories ORDER BY name"
    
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