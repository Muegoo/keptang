package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/Muegoo/keptang/backend/internal/money"
	"github.com/google/uuid"
)

type Pocket struct {
	ID     uuid.UUID
	Name   string
	Icon   string
	Color  string
	Saved  money.Satang
	Target money.Satang
}

func validatePocket(p Pocket) (Pocket, error) {
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" || len([]rune(p.Name)) > 80 {
		return Pocket{}, ErrInvalidAccount
	}
	if p.Saved < 0 || int64(p.Saved) > MaxSafeSatang {
		return Pocket{}, ErrInvalidAccount
	}
	if p.Target <= 0 || int64(p.Target) > MaxSafeSatang {
		return Pocket{}, ErrInvalidAccount
	}
	switch p.Icon {
	case "shield", "plane", "home", "wallet", "car", "receipt":
	default:
		p.Icon = "shield"
	}
	switch p.Color {
	case "blue", "mint", "violet":
	default:
		p.Color = "blue"
	}
	return p, nil
}

func (s *Store) ListPockets(ctx context.Context, userID uuid.UUID) ([]Pocket, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, name, icon, color, saved_satang, target_satang FROM pockets WHERE user_id=$1 ORDER BY created_at, id`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Pocket, 0)
	for rows.Next() {
		var p Pocket
		var saved, target int64
		if err := rows.Scan(&p.ID, &p.Name, &p.Icon, &p.Color, &saved, &target); err != nil {
			return nil, err
		}
		p.Saved = money.Satang(saved)
		p.Target = money.Satang(target)
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) CreatePocket(ctx context.Context, userID uuid.UUID, in Pocket) (Pocket, error) {
	p, err := validatePocket(in)
	if err != nil {
		return Pocket{}, err
	}
	err = s.db.QueryRowContext(ctx,
		`INSERT INTO pockets(user_id, name, icon, color, saved_satang, target_satang)
		 VALUES($1, $2, $3, $4, $5, $6) RETURNING id`,
		userID, p.Name, p.Icon, p.Color, int64(p.Saved), int64(p.Target),
	).Scan(&p.ID)
	if err != nil {
		return Pocket{}, err
	}
	return p, nil
}

func (s *Store) UpdatePocket(ctx context.Context, userID, id uuid.UUID, in Pocket) (Pocket, error) {
	p, err := validatePocket(in)
	if err != nil {
		return Pocket{}, err
	}
	p.ID = id
	err = s.db.QueryRowContext(ctx,
		`UPDATE pockets SET name=$1, icon=$2, color=$3, saved_satang=$4, target_satang=$5, updated_at=now()
		 WHERE id=$6 AND user_id=$7 RETURNING id`,
		p.Name, p.Icon, p.Color, int64(p.Saved), int64(p.Target), id, userID,
	).Scan(&p.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return Pocket{}, ErrNotFound
	}
	if err != nil {
		return Pocket{}, err
	}
	return p, nil
}

func (s *Store) DeletePocket(ctx context.Context, userID, id uuid.UUID) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM pockets WHERE id=$1 AND user_id=$2`, id, userID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
