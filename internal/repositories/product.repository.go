package repositories

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/FebryanHernanda/minitask-d2w10/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductRepository struct {
	db *pgxpool.Pool
}

func NewProductRepository(db *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) PatchProduct(ctx context.Context, id int, fields models.Product) (*models.Product, error) {
	setClauses := []string{}
	values := []any{}

	if fields.Name != nil {
		setClauses = append(setClauses, fmt.Sprintf("name=$%d", len(values)+1))
		values = append(values, *fields.Name)
	}

	if fields.Price != nil {
		setClauses = append(setClauses, fmt.Sprintf("price=$%d", len(values)+1))
		values = append(values, *fields.Price)
	}

	if len(values) == 0 {
		return nil, fmt.Errorf("no fields to update")
	}

	values = append(values, id)

	query := fmt.Sprintf(`
		UPDATE products
		SET %s, updated_at=NOW()
		WHERE id=$%d
		RETURNING id, name, price, created_at, updated_at
	`, strings.Join(setClauses, ", "), len(values))

	row := r.db.QueryRow(ctx, query, values...)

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
