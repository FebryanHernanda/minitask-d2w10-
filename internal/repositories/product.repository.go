package repositories

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/FebryanHernanda/minitask-d2w10/internal/configs"
	"github.com/FebryanHernanda/minitask-d2w10/internal/models"
	"github.com/jackc/pgx/v5"
)

type ProductRepository struct{}

func NewProductRepository() *ProductRepository {
	return &ProductRepository{}
}

func (r *ProductRepository) PatchProduct(ctx context.Context, id int, fields map[string]interface{}) (*models.Product, error) {
	if len(fields) == 0 {
		return nil, fmt.Errorf("no fields to update")
	}

	setClauses := []string{}
	values := []interface{}{}

	i := 1
	for k, v := range fields {
		setClauses = append(setClauses, fmt.Sprintf("%s=$%d", k, i))
		values = append(values, v)
		i++
	}

	values = append(values, id)

	query := fmt.Sprintf(`
		UPDATE products
		SET %s, updated_at=NOW()
		WHERE id=$%d
		RETURNING id, name, price, created_at, updated_at
	`, strings.Join(setClauses, ", "), i)

	row := configs.DB.QueryRow(ctx, query, values...)

	var updated models.Product
	err := row.Scan(&updated.ID, &updated.Name, &updated.Price, &updated.CreatedAt, &updated.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("product not found")
		}
		return nil, err
	}

	return &updated, nil
}
